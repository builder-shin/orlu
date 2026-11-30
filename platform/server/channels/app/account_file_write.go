// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/app/internal/accountfilewrite"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (a *App) recoverAccountFileWrites(rctx request.CTX, after string) string {
	backend, ok := a.Srv().FileBackend().(filestore.ManagedMultipartBackend)
	if !ok {
		return after
	}
	journal := a.Srv().Store().AccountFileWrite()
	w := accountfilewrite.New(journal, backend)
	ctx, cancel := context.WithTimeout(rctx.Context(), 4*time.Minute)
	defer cancel()
	rctx = rctx.WithContext(ctx)

	for {
		ops, err := journal.List(rctx, "", after, 100)
		if err != nil {
			rctx.Logger().Warn("Could not list managed file writes")
			return after
		}
		for _, op := range ops {
			if ctx.Err() != nil {
				return after
			}
			after = op.ID
			if err := w.Recover(rctx, op); err != nil && !errors.Is(err, store.ErrFileWriteFenced) && !errors.Is(err, sql.ErrNoRows) {
				rctx.Logger().Warn("Managed file write recovery will retry")
			}
		}
		if len(ops) < 100 {
			after = ""
			break
		}
	}
	if !a.Srv().requiresManagedFiles() {
		return after
	}
	_, ns, namespaceErr := a.rawFileNamespace()
	if namespaceErr == nil {
		afterKey := ""
		for ctx.Err() == nil {
			keys, err := journal.LegacyUploadPaths(rctx, ns, afterKey)
			if err != nil || len(keys) == 0 {
				break
			}
			for _, key := range keys {
				if err = a.drainRawFileKeys(rctx, ns.StorageID, []string{key}); err != nil && !errors.Is(err, store.ErrAccountDeletionPending) {
					rctx.Logger().Debug("File retirement will retry")
				}
			}
			afterKey = keys[len(keys)-1]
			if len(keys) < 100 {
				break
			}
		}
	}
	if err := backend.WalkManagedUploads(ctx, "", 1000, func(u filestore.ManagedUpload) error { return w.CleanupAnonymous(rctx, u) }); err != nil {
		rctx.Logger().Warn("Managed multipart prefix cleanup is unavailable")
	}
	return after
}

func (a *App) writeUploadOriginal(rctx request.CTX, t *UploadFileTask, input io.Reader) (int64, *model.AppError) {
	if !a.Srv().requiresManagedFiles() {
		return t.writeFile(input, t.fileinfo.Path)
	}
	if (rctx.Session().UserId != "" && rctx.Session().UserId != t.UserId) || t.UserId == model.BookmarkFileOwner || t.UserId == model.UploadNoUserID || t.purpose != "" || t.fileinfo.PreviewPath != "" || t.fileinfo.ThumbnailPath != "" {
		return a.writeManagedFileSet(rctx, t, input)
	}
	journal := a.Srv().Store().AccountFileWrite()
	backend, ok := a.Srv().FileBackend().(filestore.ManagedMultipartBackend)
	if !ok {
		return 0, model.NewAppError("UploadFileX", "api.file.write_file.app_error", nil, "", http.StatusServiceUnavailable)
	}
	w := accountfilewrite.New(journal, backend)
	binding := model.AccountFileWriteBinding{Purpose: model.FilePurposeOriginal, ChannelID: t.ChannelId}
	op, err := w.WriteFor(rctx, t.fileinfo, input, t.maxFileSize, *a.Config().FileSettings.AmazonS3UploadPartSizeBytes, t.UserId, binding, nil)
	if errors.Is(err, store.ErrUserBlock) {
		return 0, userBlockError(err)
	}
	if errors.Is(err, store.ErrConversationReadOnly) {
		return 0, model.NewAppError("UploadFileX", "app.upload.create.cannot_upload_to_restricted_dm.error", nil, "", http.StatusBadRequest).Wrap(err)
	}
	if errors.Is(err, accountfilewrite.ErrTooLarge) {
		return 0, t.newAppError("api.file.upload_file.too_large_detailed.app_error", http.StatusRequestEntityTooLarge, "Length", t.ContentLength, "Limit", t.maxFileSize)
	}
	if err != nil {
		return 0, model.NewAppError("UploadFileX", "api.file.write_file.app_error", nil, "", http.StatusInternalServerError)
	}
	t.fileinfo.Path = op.Key
	t.saveToDatabase = func(rctx request.CTX, info *model.FileInfo) (*model.FileInfo, error) {
		if err := journal.CommitFileInfo(rctx, op, info); err != nil {
			// A lost COMMIT reply may hide an installed reference. Read it from the
			// primary without a cache before asking a client to start a new upload.
			installed, readErr := a.Srv().Store().FileInfo().GetByIds([]string{op.FileID}, false, false, true)
			if readErr != nil {
				return nil, errors.Join(err, readErr)
			}
			if len(installed) != 1 || installed[0].Id != op.FileID || installed[0].CreatorId != op.OwnerID || installed[0].Path != op.Key || installed[0].Size != op.Size {
				return nil, err
			}
			return installed[0], nil
		}
		return info, nil
	}
	return op.Size, nil
}

func managedFileError(err error) *model.AppError {
	if err == nil {
		return nil
	}
	return model.NewAppError("accountFileWrite", "api.file.write_file.app_error", nil, "", http.StatusServiceUnavailable).Wrap(err)
}

// An S3 writer may span a configuration change or a private deletion job. Its
// journal is independent of whether the public deletion endpoint is accepting requests.
func (s *Server) requiresManagedFiles() bool {
	_, s3 := s.FileBackend().(filestore.ManagedMultipartBackend)
	return s3 || *s.platform.Config().ServiceSettings.EnableSelfServiceAccountDeletion
}

func (s *Server) ownsFileStorage(op *model.AccountFileWrite) bool {
	backend, ok := s.FileBackend().(filestore.ManagedMultipartBackend)
	return ok && backend.ManagedStorageID() == op.StorageID
}

func (s *Server) managedFileWriter() (accountfilewrite.Writer, *model.AppError) {
	backend, ok := s.FileBackend().(filestore.ManagedMultipartBackend)
	if !ok {
		return accountfilewrite.Writer{}, managedFileError(errors.New("managed multipart storage required"))
	}
	return accountfilewrite.New(s.Store().AccountFileWrite(), backend), nil
}

func (a *App) writeManagedFileSet(rctx request.CTX, t *UploadFileTask, input io.Reader) (int64, *model.AppError) {
	owner := t.UserId
	if owner == model.BookmarkFileOwner || owner == model.UploadNoUserID {
		owner = rctx.Session().UserId
	}
	if t.payloadOwner != "" {
		owner = t.payloadOwner
	}
	binding := model.AccountFileWriteBinding{Purpose: t.purpose, ChannelID: t.ChannelId, ActorID: rctx.Session().UserId}
	if binding.Purpose == "" {
		binding.Purpose = model.FilePurposeOriginal
	}
	if binding.ActorID == owner {
		binding.ActorID = ""
	}
	writer, appErr := a.Srv().managedFileWriter()
	if appErr != nil {
		return 0, appErr
	}
	partSize := *a.Config().FileSettings.AmazonS3UploadPartSizeBytes
	template := *t.fileinfo
	source := importFileSource(rctx, &binding)
	original, err := writer.WriteFor(rctx, &template, input, t.maxFileSize, partSize, owner, binding, source)
	if err != nil {
		if errors.Is(err, accountfilewrite.ErrTooLarge) {
			return 0, t.newAppError("api.file.upload_file.too_large_detailed.app_error", http.StatusRequestEntityTooLarge, "Length", t.ContentLength, "Limit", t.maxFileSize)
		}
		return 0, managedFileError(err)
	}
	t.fileinfo.Path = original.Key
	finish := a.bindManagedDerivatives(rctx, t, writer, original, source)
	t.saveToDatabase = func(rctx request.CTX, info *model.FileInfo) (*model.FileInfo, error) {
		if err := finish(); err != nil {
			return nil, err
		}
		return a.commitManagedFileSet(rctx, original, info, source)
	}
	return original.Size, nil
}

func (a *App) bindManagedDerivatives(rctx request.CTX, t *UploadFileTask, writer accountfilewrite.Writer, original *model.AccountFileWrite, source *model.FileInfo) func() error {
	template := *t.fileinfo
	partSize := *a.Config().FileSettings.AmazonS3UploadPartSizeBytes
	var preview, thumb string
	var writeErr error
	var resultMu sync.Mutex
	t.writeFile = func(r io.Reader, path string) (int64, *model.AppError) {
		derived := template
		reader := bufio.NewReader(r)
		prefix, err := reader.Peek(12)
		if err != nil {
			return 0, managedFileError(err)
		}
		derived.MimeType = http.DetectContentType(prefix)
		op, err := writer.WriteFor(rctx, &derived, reader, t.maxFileSize, partSize, original.OwnerID, original.AccountFileWriteBinding, source)
		resultMu.Lock()
		defer resultMu.Unlock()
		if err != nil {
			writeErr = err
			return 0, managedFileError(err)
		}
		if path == template.PreviewPath {
			preview = op.Key
		} else {
			thumb = op.Key
		}
		return op.Size, nil
	}
	return func() error {
		if writeErr != nil {
			return writeErr
		}
		if (template.PreviewPath != "" && preview == "") || (template.ThumbnailPath != "" && thumb == "") {
			return errors.New("image derivative unavailable")
		}
		t.fileinfo.PreviewPath, t.fileinfo.ThumbnailPath = preview, thumb
		return nil
	}
}

func (a *App) commitManagedFileSet(rctx request.CTX, op *model.AccountFileWrite, info, source *model.FileInfo) (*model.FileInfo, error) {
	if err := a.Srv().Store().AccountFileWrite().CommitFileSet(rctx, op, info, source); err != nil {
		saved, readErr := a.Srv().Store().FileInfo().GetByIds([]string{info.Id}, false, false, true)
		if readErr != nil {
			return nil, errors.Join(err, readErr)
		}
		if len(saved) != 1 || saved[0].CreatorId != info.CreatorId || saved[0].Path != info.Path || saved[0].PreviewPath != info.PreviewPath || saved[0].ThumbnailPath != info.ThumbnailPath || saved[0].Size != info.Size {
			return nil, err
		}
		return saved[0], nil
	}
	return info, nil
}

func (a *App) rawFileNamespace() (purgeFileBackend, model.AccountFileNamespace, error) {
	b, ok := a.Srv().FileBackend().(purgeFileBackend)
	if !ok {
		return nil, model.AccountFileNamespace{}, store.ErrFileWriteFenced
	}
	prefix, err := b.AccountFilePrefix()
	return b, model.AccountFileNamespace{StorageID: b.ManagedStorageID(), Prefix: prefix}, err
}

func (a *App) drainRawFileKeys(r request.CTX, expectedID string, keys []string) error {
	b, ns, err := a.rawFileNamespace()
	if err != nil {
		return err
	}
	if ns.StorageID != expectedID {
		return store.ErrFileWriteFenced
	}
	for _, key := range keys {
		if err = a.Srv().Store().AccountFileWrite().RemoveLegacyUploadPath(r, ns, key, func(k string, size *int64) error { return b.PurgeAccountFile(r.Context(), k, size) }, func(id, post string) error { return a.Srv().Store().FileInfo().FlushRetiredFile(r, id, post) }); err != nil {
			return err
		}
	}
	_, now, err := a.rawFileNamespace()
	if err != nil {
		return err
	}
	if now != ns {
		return store.ErrFileWriteFenced
	}
	return nil
}

func (a *App) retireFileSnapshot(r request.CTX, postID, userID string, observed []*model.FileInfo) error {
	_, ns, err := a.rawFileNamespace()
	if err != nil {
		return err
	}
	retired, err := a.Srv().Store().FileInfo().RetireFiles(r, model.AccountFileRemoval{AccountFileNamespace: ns, PostID: postID, UserID: userID}, observed)
	if err != nil {
		return err
	}
	return a.drainRawFileKeys(r, ns.StorageID, retired.Keys)
}
