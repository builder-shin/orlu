// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"database/sql"
	"errors"
	"io"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (a *App) writeReportPart(jobID string, part int, body io.Reader, size int64, legacyKey string) *model.AppError {
	if !a.Srv().requiresManagedFiles() {
		_, err := a.WriteFile(body, legacyKey)
		return err
	}
	ctx := request.EmptyContext(a.Srv().Log()).With(RequestContextWithMaster)
	job, err := a.Srv().Store().Job().Get(ctx, jobID)
	if err != nil {
		return managedFileError(err)
	}
	if job.Type != model.JobTypeExportUsersToCSV {
		return managedFileError(store.ErrFileWriteFenced)
	}
	owner := job.Data["requesting_user_id"]
	info := &model.FileInfo{Id: jobID, CreatorId: owner, MimeType: "text/csv"}
	w, appErr := a.Srv().managedFileWriter()
	if appErr != nil {
		return appErr
	}
	op, err := w.WriteFor(ctx, info, body, size, *a.Config().FileSettings.AmazonS3UploadPartSizeBytes, owner, model.AccountFileWriteBinding{Purpose: model.FilePurposeReport}, nil)
	if err != nil {
		return managedFileError(err)
	}
	return managedFileError(a.Srv().Store().AccountFileWrite().LinkReportPart(ctx, op, part))
}

func (a *App) reportPart(jobID string, part int) (*model.AccountFileWrite, *model.AppError) {
	ctx := request.EmptyContext(a.Srv().Log())
	op, err := a.Srv().Store().AccountFileWrite().ReportPart(ctx, jobID, part)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err == nil && !a.Srv().ownsFileStorage(op) {
		return nil, managedFileError(store.ErrFileWriteFenced)
	}
	return op, managedFileError(err)
}

func (a *App) removeReportPart(jobID string, part int) *model.AppError {
	op, appErr := a.reportPart(jobID, part)
	if appErr != nil {
		return appErr
	}
	if op == nil {
		if a.Srv().requiresManagedFiles() {
			r := request.EmptyContext(a.Srv().Log())
			_, ns, err := a.rawFileNamespace()
			if err != nil {
				return managedFileError(err)
			}
			keys, err := a.Srv().Store().AccountFileWrite().RetireLegacyReportPart(r, ns, jobID, part)
			if err == nil {
				err = a.drainRawFileKeys(r, ns.StorageID, keys)
			}
			return managedFileError(err)
		}
		return a.RemoveFile(makeFilePath(jobID, part, "csv"))
	}
	ctx := request.EmptyContext(a.Srv().Log())
	w, appErr := a.Srv().managedFileWriter()
	if appErr != nil {
		return appErr
	}
	if err := a.Srv().Store().AccountFileWrite().RetireReportPart(ctx, op); err != nil {
		return managedFileError(err)
	}
	if err := w.Recover(ctx, op); err != nil {
		return managedFileError(err)
	}
	return managedFileError(a.drainRawFileKeys(ctx, op.StorageID, []string{op.Key}))
}
