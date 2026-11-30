// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (a *App) copyManagedAttachment(rctx request.CTX, fileID, expectedPost, targetChannel, actorID string, move bool) (*model.FileInfo, *model.AppError) {
	rows, err := a.Srv().Store().FileInfo().GetByIds([]string{fileID}, false, false, true)
	if err != nil {
		return nil, managedFileError(err)
	}
	if len(rows) != 1 || !model.IsValidId(actorID) {
		return nil, managedFileError(store.ErrFileWriteFenced)
	}
	source := rows[0]
	if expectedPost != "" && source.PostId != expectedPost {
		return nil, managedFileError(store.ErrFileWriteFenced)
	}
	if source.PostId != "" {
		post, err := a.Srv().Store().Post().GetSingle(rctx.With(RequestContextWithMaster), source.PostId, false)
		if err != nil {
			return nil, managedFileError(err)
		}
		if source.ChannelId != "" && source.ChannelId != post.ChannelId {
			return nil, managedFileError(store.ErrFileWriteFenced)
		}
		// Older attachments recorded their channel on the post alone.
		source.ChannelId = post.ChannelId
	}
	journal := a.Srv().Store().AccountFileWrite()
	sourceOwner, err := journal.FilePayloadOwner(rctx, fileID)
	if err != nil || !model.IsValidId(sourceOwner) {
		return nil, managedFileError(errors.Join(err, store.ErrFileWriteFenced))
	}
	if targetChannel == "" {
		targetChannel = source.ChannelId
	}
	if appErr := a.authorizeManagedFileCopy(rctx, source, actorID, targetChannel); appErr != nil {
		return nil, appErr
	}
	dest := *source
	dest.Id, dest.CreatorId, dest.ChannelId, dest.PostId = model.NewId(), actorID, targetChannel, ""
	owner := actorID
	if move {
		owner = sourceOwner
		dest.CreatorId = model.UploadNoUserID
	}
	dest.CreateAt = model.GetMillis()
	dest.UpdateAt = dest.CreateAt
	dest.RemoteId = nil
	binding := model.AccountFileWriteBinding{Purpose: model.FilePurposeCopy, SourceFileID: fileID, SourceOwnerID: sourceOwner, ActorID: actorID, ChannelID: targetChannel}
	writer, appErr := a.Srv().managedFileWriter()
	if appErr != nil {
		return nil, appErr
	}
	var original *model.AccountFileWrite
	for i, field := range [](*string){&dest.Path, &dest.PreviewPath, &dest.ThumbnailPath} {
		if *field == "" {
			continue
		}
		r, appErr := a.FileReader(*field)
		if appErr != nil {
			return nil, appErr
		}
		digest := sha256.New()
		tmpl := dest
		var sourceBytes io.Reader = r
		if i > 0 {
			buffered := bufio.NewReader(r)
			first, peekErr := buffered.Peek(12)
			if peekErr != nil {
				r.Close()
				return nil, managedFileError(peekErr)
			}
			tmpl.MimeType = http.DetectContentType(first)
			sourceBytes = buffered
		}
		op, err := writer.WriteFor(rctx, &tmpl, io.TeeReader(sourceBytes, digest), *a.Config().FileSettings.MaxFileSize, *a.Config().FileSettings.AmazonS3UploadPartSizeBytes, owner, binding, source)
		r.Close()
		if err != nil {
			return nil, managedFileError(err)
		}
		if i == 0 {
			original = op
			if op.Size != source.Size {
				return nil, managedFileError(errors.New("copy length mismatch"))
			}
		}
		stored, appErr := a.FileReader(op.Key)
		if appErr != nil {
			return nil, appErr
		}
		remoteDigest := sha256.New()
		n, err := io.Copy(remoteDigest, stored)
		stored.Close()
		if err != nil || n != op.Size || !bytes.Equal(remoteDigest.Sum(nil), digest.Sum(nil)) {
			return nil, managedFileError(errors.New("copy integrity verification failed"))
		}
		*field = op.Key
	}
	if appErr := a.authorizeManagedFileCopy(rctx, source, actorID, targetChannel); appErr != nil {
		return nil, appErr
	}
	saved, err := a.commitManagedFileSet(rctx, original, &dest, source)
	return saved, managedFileError(err)
}

func (a *App) authorizeManagedFileCopy(rctx request.CTX, source *model.FileInfo, actorID, targetChannel string) *model.AppError {
	actor, appErr := a.GetUser(rctx, actorID)
	if appErr != nil {
		return appErr
	}
	if source.ChannelId != "" {
		ch, appErr := a.GetChannel(rctx, source.ChannelId)
		if appErr != nil {
			return appErr
		}
		read, _ := a.HasPermissionToReadChannel(rctx, actor.Id, ch)
		if (source.CreatorId != actorID && !read) || !a.HasPermissionToChannelAction(rctx, actorID, actor.Roles, ch.Id, model.AccessControlPolicyActionDownloadFileAttachment) {
			return model.NewAppError("copyManagedAttachment", "api.file.get_file.abac_denied.app_error", nil, "", http.StatusForbidden)
		}
	} else if source.CreatorId != actorID {
		return managedFileError(store.ErrFileWriteFenced)
	}
	if targetChannel != "" {
		allowed, _ := a.HasPermissionToChannel(rctx, actorID, targetChannel, model.PermissionUploadFile)
		if !allowed || !a.HasPermissionToChannelAction(rctx, actorID, actor.Roles, targetChannel, model.AccessControlPolicyActionUploadFileAttachment) {
			return model.NewAppError("copyManagedAttachment", "api.file.upload_file.abac_denied.app_error", nil, "", http.StatusForbidden)
		}
	}

	return nil
}
