// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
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
	if !*a.Config().ServiceSettings.EnableSelfServiceAccountDeletion {
		return after
	}
	if err := backend.WalkManagedUploads(ctx, "", 1000, func(u filestore.ManagedUpload) error { return w.CleanupAnonymous(rctx, u) }); err != nil {
		rctx.Logger().Warn("Managed multipart prefix cleanup is unavailable")
	}
	return after
}

func (a *App) writeUploadOriginal(rctx request.CTX, t *UploadFileTask, input io.Reader) (int64, *model.AppError) {
	if !*a.Config().ServiceSettings.EnableSelfServiceAccountDeletion || t.UserId == "nouser" || t.UserId == model.BookmarkFileOwner {
		return t.writeFile(input, t.fileinfo.Path)
	}
	journal := a.Srv().Store().AccountFileWrite()
	backend, ok := a.Srv().FileBackend().(filestore.ManagedMultipartBackend)
	if !ok {
		return 0, model.NewAppError("UploadFileX", "api.file.write_file.app_error", nil, "", http.StatusServiceUnavailable)
	}
	w := accountfilewrite.New(journal, backend)
	op, err := w.Write(rctx, t.fileinfo, input, t.maxFileSize, *a.Config().FileSettings.AmazonS3UploadPartSizeBytes)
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
