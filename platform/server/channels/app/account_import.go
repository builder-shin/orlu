// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"

	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type sourceImport struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// Register while holding the same mutex as post-commit cancellation. A
// freeze after the primary read must observe this registration. A freeze
// before the read makes the owner ineligible even after a process restart.
func (a *App) beginSourceImport(r request.CTX) (request.CTX, func(), error) {
	ref, _ := r.Context().Value(importArchiveContextKey{}).(*importArchiveReference)
	if ref == nil {
		return r, func() {}, nil
	}
	s := a.Srv()
	s.importSourceMu.Lock()
	defer s.importSourceMu.Unlock()
	st := s.Store()
	ids, err := st.AccountFileWrite().ImportSourceIDs(r, ref.file.Path, false)
	if err != nil || len(ids) != 1 || ids[0] != ref.file.Id {
		return r, nil, store.ErrFileWriteFenced
	}
	current, err := st.AccountFileWrite().FilePayloadOwner(r, ref.file.Id)
	if err != nil || current != ref.ownerID {
		return r, nil, store.ErrFileWriteFenced
	}
	if current == model.UploadNoUserID {
		return r, func() {}, nil
	}
	owner, err := st.User().Get(r.With(RequestContextWithMaster), current)
	if err != nil || owner.DeleteAt != 0 {
		return r, nil, store.ErrFileWriteFenced
	}
	ctx, cancel := context.WithCancel(r.Context())
	run := &sourceImport{cancel: cancel, done: make(chan struct{})}
	if s.activeImports == nil {
		s.activeImports = make(map[string]map[*sourceImport]struct{})
	}
	if s.activeImports[current] == nil {
		s.activeImports[current] = make(map[*sourceImport]struct{})
	}
	s.activeImports[current][run] = struct{}{}
	return r.WithContext(ctx), func() {
		s.importSourceMu.Lock()
		defer s.importSourceMu.Unlock()
		cancel()
		delete(s.activeImports[current], run)
		if len(s.activeImports[current]) == 0 {
			delete(s.activeImports, current)
		}
		close(run.done)
	}, nil
}

func (s *Server) cancelSourceImports(owner string) []<-chan struct{} {
	s.importSourceMu.Lock()
	defer s.importSourceMu.Unlock()
	var pending []<-chan struct{}
	for run := range s.activeImports[owner] {
		run.cancel()
		pending = append(pending, run.done)
	}
	return pending
}

type openImportContextKey struct{}

// Keep the archive registered from before Reader opens until the worker exits,
// including ZIP directory reads, attachment reads and import job bookkeeping.
func (a *App) OpenImportFile(r request.CTX, path string) (request.CTX, filestore.ReadCloseSeeker, func(), *model.AppError) {
	ref, _ := r.Context().Value(importArchiveContextKey{}).(*importArchiveReference)
	if ref != nil && ref.file.Path != path {
		return r, nil, nil, managedFileError(store.ErrFileWriteFenced)
	}
	r, finish, err := a.beginSourceImport(r)
	if err != nil {
		return r, nil, nil, managedFileError(err)
	}
	var raw filestore.ReadCloseSeeker
	var appErr *model.AppError
	if backend, ok := a.FileBackend().(interface {
		ReaderContext(context.Context, string) (filestore.ReadCloseSeeker, error)
	}); ref != nil && ok {
		raw, err = backend.ReaderContext(r.Context(), path)
		if err != nil {
			finish()
			return r, nil, nil, managedFileError(err)
		}
	} else {
		raw, appErr = a.FileReader(path)
	}
	if appErr != nil {
		finish()
		return r, nil, nil, appErr
	}
	closeFile := sync.OnceFunc(func() { _ = raw.Close() })
	stop := context.AfterFunc(r.Context(), closeFile)
	release := sync.OnceFunc(func() {
		stop()
		closeFile()
		finish()
	})
	if err := r.Context().Err(); err != nil {
		release()
		return r, nil, nil, managedFileError(err)
	}
	if ref != nil {
		r = r.WithContext(context.WithValue(r.Context(), openImportContextKey{}, ref))
	}
	return r, raw, release, nil
}

// The worker owns the ZIP reader and interrupts all its derived readers through
// OpenImportFile. A directly supplied owner-bound JSONL stream needs its own
// interruptible reader or an in-memory source.
func (a *App) beginBulkSource(r request.CTX, reader io.Reader) (request.CTX, func(), error) {
	ref, _ := r.Context().Value(importArchiveContextKey{}).(*importArchiveReference)
	if ref == nil || r.Context().Value(openImportContextKey{}) == ref {
		return r, func() {}, r.Context().Err()
	}
	r, finish, err := a.beginSourceImport(r)
	if err != nil {
		return r, nil, err
	}
	if ref.ownerID == model.UploadNoUserID {
		return r, finish, nil
	}
	switch src := reader.(type) {
	case io.ReadCloser:
		done := make(chan struct{})
		stop := context.AfterFunc(r.Context(), func() {
			defer close(done)
			_ = src.Close()
		})
		return r, func() {
			if !stop() {
				<-done
			}
			finish()
		}, nil
	case *strings.Reader, *bytes.Reader, *bytes.Buffer:
		return r, finish, nil
	default:
		finish()
		return r, nil, store.ErrFileWriteFenced
	}
}
