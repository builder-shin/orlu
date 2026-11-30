// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"bytes"
	"errors"
	"io"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

func (s *Server) profilePath(rctx request.CTX, id string) (string, string, *model.AppError) {
	pointer, err := s.Store().AccountFileWrite().ProfilePointer(rctx, id)
	if err != nil {
		return "", "", managedFileError(err)
	}
	if pointer != "" {
		op, err := s.Store().AccountFileWrite().Get(rctx, pointer)
		if err != nil {
			return "", "", managedFileError(err)
		}
		if !s.ownsFileStorage(op) || op.OwnerID != id || op.State != model.FileWriteLinked ||
			(op.Purpose != model.FilePurposeProfile && op.Purpose != model.FilePurposeImportedProfile) {
			return "", "", managedFileError(store.ErrFileWriteFenced)
		}
		return op.Key, pointer, nil
	}
	return getProfileImagePath(id), "", nil
}

func (s *Server) storeManagedProfile(rctx request.CTX, id, previous, purpose string, pictureUpdate int64, body io.Reader) *model.AppError {
	writer, appErr := s.managedFileWriter()
	if appErr != nil {
		return appErr
	}
	info := &model.FileInfo{Id: id, CreatorId: id, MimeType: "image/png"}
	actor := rctx.Session().UserId
	if actor == id {
		actor = ""
	}
	binding := model.AccountFileWriteBinding{Purpose: purpose, ActorID: actor}
	source := importFileSource(rctx, &binding)
	op, err := writer.WriteFor(rctx, info, body, *s.platform.Config().FileSettings.MaxFileSize, *s.platform.Config().FileSettings.AmazonS3UploadPartSizeBytes, id, binding, source)
	if err != nil {
		return managedFileError(err)
	}
	journal := s.Store().AccountFileWrite()
	if err := journal.CommitProfile(rctx, op, previous, pictureUpdate, source); err != nil {
		actual, readErr := journal.ProfilePointer(rctx, id)
		if readErr != nil || actual != op.ID {
			return managedFileError(errors.Join(err, readErr))
		}
	}
	return nil
}

func (s *Server) readManagedProfile(user *model.User) ([]byte, bool, *model.AppError) {
	rctx := request.EmptyContext(s.Log())
	path, previous, appErr := s.profilePath(rctx, user.Id)
	if appErr != nil {
		return nil, false, appErr
	}
	data, err := s.ReadFile(path)
	if err == nil {
		return data, false, nil
	}
	if previous != "" {
		return nil, false, err
	}
	// Only a confirmed missing legacy object may trigger a new default.
	exists, existErr := s.FileBackend().FileExists(path)
	if existErr != nil || exists {
		return nil, false, err
	}
	actual, readErr := s.Store().User().Get(rctx.With(RequestContextWithMaster), user.Id)
	if readErr != nil {
		return nil, false, managedFileError(readErr)
	}
	data, appErr = s.GetDefaultProfileImage(actual)
	if appErr != nil {
		return nil, false, appErr
	}
	if actual.LastPictureUpdate == 0 && actual.DeleteAt == 0 {
		if appErr = s.storeManagedProfile(rctx, user.Id, previous, model.FilePurposeProfile, 0, bytes.NewReader(data)); appErr != nil {
			if errors.Is(appErr, store.ErrFileWriteFenced) {
				path, winner, err := s.profilePath(rctx, user.Id)
				if err == nil && winner != "" {
					stored, readErr := s.ReadFile(path)
					return stored, false, readErr
				}
			}
			return nil, false, appErr
		}
	}
	return data, true, nil
}
