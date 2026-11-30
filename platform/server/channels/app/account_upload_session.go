// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/app/internal/accountfilewrite"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (a *App) uploadManagedData(rctx request.CTX, us *model.UploadSession, input io.Reader) (*model.FileInfo, *model.AppError) {
	writer, appErr := a.Srv().managedFileWriter()
	if appErr != nil {
		return nil, appErr
	}
	writer = writer.ForUploadSession(us)
	journal := a.Srv().Store().AccountFileWrite()
	id := us.ReqFileId
	if id == "" {
		id = us.Id
	}
	var prefix *model.AccountFileWrite
	if strings.HasPrefix(us.Path, "managed-files/") {
		var err error
		prefix, err = journal.Get(rctx, strings.TrimPrefix(us.Path, "managed-files/"))
		if err != nil {
			return nil, managedFileError(err)
		}
		if !a.Srv().ownsFileStorage(prefix) || prefix.OwnerID != us.UserId || prefix.FileID != id || prefix.Size != us.FileOffset || prefix.Purpose != model.FilePurposeSession || prefix.State != model.FileWriteLinked {
			return nil, managedFileError(store.ErrFileWriteFenced)
		}
	}
	if us.FileOffset < us.FileSize || !strings.HasPrefix(us.Path, "managed-files/") {
		// Each append creates a fresh generation. A rejected writer cannot overwrite the winner.
		input = io.LimitReader(input, us.FileSize-us.FileOffset)
		if us.FileOffset > 0 {
			key := us.Path
			if us.Type == model.UploadTypeImport && !strings.HasPrefix(key, "managed-files/") {
				key += model.IncompleteUploadSuffix
			}
			n, err := a.FileSize(key)
			if err != nil {
				return nil, err
			}
			if n != us.FileOffset {
				return nil, managedFileError(errors.New("upload prefix size differs from accepted offset"))
			}
			prefix, err := a.FileReader(key)
			if err != nil {
				return nil, err
			}
			defer prefix.Close()
			input = io.MultiReader(prefix, input)
		}
		info := model.NewInfo(us.Filename)
		info.Id, info.CreatorId, info.ChannelId = id, us.UserId, us.ChannelId
		actor := rctx.Session().UserId
		if actor == us.UserId {
			actor = ""
		}
		binding := model.AccountFileWriteBinding{Purpose: model.FilePurposeSession, ActorID: actor, ChannelID: us.ChannelId}
		op, err := writer.WriteFor(rctx, info, input, us.FileSize, *a.Config().FileSettings.AmazonS3UploadPartSizeBytes, us.UserId, binding, nil)
		if err != nil {
			return nil, managedFileError(err)
		}
		if us.FileOffset == 0 && op.Size < minFirstPartSize && op.Size != us.FileSize {
			return nil, model.NewAppError("UploadData", "app.upload.upload_data.first_part_too_small.app_error", map[string]any{"Size": minFirstPartSize}, "", http.StatusBadRequest)
		}
		if err := journal.CommitUpload(rctx, op, us, nil); err != nil {
			current, readErr := a.GetUploadSession(rctx.With(RequestContextWithMaster), us.Id)
			if readErr != nil || current.Path != op.Key || current.FileOffset != op.Size {
				return nil, managedFileError(err)
			}
		}
		us.Path, us.FileOffset = op.Key, op.Size
		// Linking ends the request actor's temporary obligation.
		op.ActorID = ""
		prefix = op
	}
	if us.FileOffset != us.FileSize {
		return nil, nil
	}
	return a.finishManagedUpload(rctx, us, prefix, writer)
}

func (a *App) finishManagedUpload(rctx request.CTX, us *model.UploadSession, op *model.AccountFileWrite, writer accountfilewrite.Writer) (*model.FileInfo, *model.AppError) {
	reader, appErr := a.FileReader(op.Key)
	if appErr != nil {
		return nil, appErr
	}
	defer reader.Close()
	info, err := a.genFileInfoFromReader(us.Filename, reader, us.FileSize)
	if err != nil {
		return nil, managedFileError(err)
	}
	info.Id, info.CreatorId, info.ChannelId, info.Path, info.RemoteId = op.FileID, us.UserId, us.ChannelId, op.Key, new(us.RemoteId)
	if info.IsImage() && !info.IsSvg() {
		if _, err = reader.Seek(0, io.SeekStart); err != nil {
			return nil, managedFileError(err)
		}
		t := &UploadFileTask{Logger: rctx.Logger(), Name: info.Name, Input: reader, ContentLength: us.FileSize, Timestamp: time.Now(), ChannelId: us.ChannelId, UserId: us.UserId,
			maxFileSize: *a.Config().FileSettings.MaxFileSize, maxImageRes: *a.Config().FileSettings.MaxImageResolution, imgDecoder: a.ch.imgDecoder, imgEncoder: a.ch.imgEncoder}
		t.init(a)
		t.fileinfo = info
		if appErr := t.preprocessImage(); appErr != nil {
			return nil, appErr
		}
		finish := a.bindManagedDerivatives(rctx, t, writer, op, nil)
		if _, err = reader.Seek(0, io.SeekStart); err != nil {
			return nil, managedFileError(err)
		}
		t.postprocessImage(reader)
		if err := finish(); err != nil {
			return nil, managedFileError(err)
		}
	}
	if err := a.Srv().Store().AccountFileWrite().CommitUpload(rctx, op, us, info); err != nil {
		saved, readErr := a.Srv().Store().FileInfo().GetByIds([]string{info.Id}, false, false, true)
		if readErr != nil || len(saved) != 1 || saved[0].Path != op.Key || saved[0].CreatorId != op.OwnerID || saved[0].Size != op.Size {
			return nil, managedFileError(err)
		}
		info = saved[0]
	}
	if *a.Config().FileSettings.ExtractContent {
		snapshot := *info
		work := request.EmptyContext(rctx.Logger())
		a.Srv().GoExtraction(func() {
			if err := a.ExtractContentFromFileInfo(work, &snapshot); err != nil {
				work.Logger().Warn("File extraction failed", mlog.Err(err))
			}
		})
	}
	return info, nil
}

// Only the server-side archive resolver installs this snapshot. It adds a source
// fence to import writes and grants no permissions to the worker.
type importArchiveContextKey struct{}
type importArchiveReference struct {
	ownerID string
	file    *model.FileInfo
}

func importFileSource(rctx request.CTX, b *model.AccountFileWriteBinding) *model.FileInfo {
	if b.Purpose != model.FilePurposeImport && b.Purpose != model.FilePurposeImportedProfile {
		return nil
	}
	archive, _ := rctx.Context().Value(importArchiveContextKey{}).(*importArchiveReference)
	if archive == nil {
		return nil
	}
	b.SourceOwnerID, b.SourceFileID = archive.ownerID, archive.file.Id
	return archive.file
}

func (a *App) ResolveImportFile(rctx request.CTX, name string) (request.CTX, string, *model.AppError) {
	if filepath.Base(name) != name || name == "." || name == ".." || name == "" {
		return rctx, "", managedFileError(errors.New("invalid import name"))
	}
	key := filepath.Join(*a.Config().ImportSettings.Directory, name)
	if !a.Srv().requiresManagedFiles() {
		return rctx, key, nil
	}
	id, _, _ := strings.Cut(name, "_")
	journal := a.Srv().Store().AccountFileWrite()
	if model.IsValidId(id) {
		rows, err := journal.ManagedImports(rctx, id)
		if err != nil {
			return rctx, "", managedFileError(err)
		}
		if managed, ok := rows[name]; ok {
			key = managed
		}
	}
	ids, err := journal.ImportSourceIDs(rctx, key, false)
	if err != nil {
		return rctx, "", managedFileError(err)
	}
	if len(ids) == 0 && !model.IsValidId(id) && !strings.HasPrefix(key, "managed-files/") {
		// Administrator-provisioned imports can predate UploadSessions and have no account.
		return rctx, key, nil
	}
	if len(ids) != 1 {
		return rctx, "", managedFileError(errors.New("archive source is missing or ambiguous"))
	}
	files, err := a.Srv().Store().FileInfo().GetByIds(ids, false, false, true)
	if err != nil || len(files) != 1 || files[0].Path != key {
		return rctx, "", managedFileError(errors.Join(err, store.ErrFileWriteFenced))
	}
	owner, err := journal.FilePayloadOwner(rctx, ids[0])
	if err != nil {
		return rctx, "", managedFileError(err)
	}
	ref := &importArchiveReference{file: files[0], ownerID: owner}
	return rctx.WithContext(context.WithValue(rctx.Context(), importArchiveContextKey{}, ref)), key, nil
}

func (a *App) retireManagedImport(name string) (bool, *model.AppError) {
	ctx := request.EmptyContext(a.Srv().Log())
	op, err := a.Srv().Store().AccountFileWrite().RetireImport(ctx, name)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return true, managedFileError(err)
	}
	w, appErr := a.Srv().managedFileWriter()
	if appErr != nil {
		return true, appErr
	}
	if err = w.Recover(ctx, op); err != nil {
		return true, managedFileError(err)
	}
	// The retirement transaction recorded every FI slot under the upload ID.
	return true, a.RetireLegacyImportPath(filepath.Join(*a.Config().ImportSettings.Directory, name))
}
