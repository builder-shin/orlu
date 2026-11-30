// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"

	sq "github.com/builder-shin/orlu/platform/server/third_party/squirrel"
	"github.com/pkg/errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type SqlUploadSessionStore struct {
	*SqlStore

	uploadSessionQuery sq.SelectBuilder
}

func newSqlUploadSessionStore(sqlStore *SqlStore) store.UploadSessionStore {
	s := &SqlUploadSessionStore{
		SqlStore: sqlStore,
	}

	s.uploadSessionQuery = s.getQueryBuilder().
		Select(
			"Id",
			"Type",
			"CreateAt",
			"UserId",
			"COALESCE(ChannelId,'') AS ChannelId",
			"Filename",
			"Path",
			"FileSize",
			"FileOffset",
			"COALESCE(RemoteId,'') AS RemoteId",
			"COALESCE(ReqFileId,'') AS ReqFileId",
		).
		From("UploadSessions")

	return s
}

func (us SqlUploadSessionStore) Save(session *model.UploadSession) (*model.UploadSession, error) {
	if session == nil {
		return nil, errors.New("SqlUploadSessionStore.Save: session should not be nil")
	}
	session.PreSave()
	if err := session.IsValid(); err != nil {
		return nil, errors.Wrap(err, "SqlUploadSessionStore.Save: validation failed")
	}
	query, args, err := us.getQueryBuilder().
		Insert("UploadSessions").
		Columns("Id", "Type", "CreateAt", "UserId", "ChannelId", "Filename", "Path", "FileSize", "FileOffset", "RemoteId", "ReqFileId").
		Values(session.Id, session.Type, session.CreateAt, session.UserId, session.ChannelId, session.Filename, session.Path, session.FileSize, session.FileOffset, session.RemoteId, session.ReqFileId).
		ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "SqlUploadSessionStore.Save: failed to build query")
	}
	if err := us.writeUploadSession(session, query, args...); err != nil {
		return nil, errors.Wrap(err, "SqlUploadSessionStore.Save: failed to insert")
	}
	return session, nil
}

func (us SqlUploadSessionStore) Update(session *model.UploadSession) error {
	if session == nil {
		return errors.New("SqlUploadSessionStore.Update: session should not be nil")
	}
	if err := session.IsValid(); err != nil {
		return errors.Wrap(err, "SqlUploadSessionStore.Update: validation failed")
	}
	query, args, err := us.getQueryBuilder().
		Update("UploadSessions").
		Set("Type", session.Type).
		Set("CreateAt", session.CreateAt).
		Set("Filename", session.Filename).
		Set("Path", session.Path).
		Set("FileSize", session.FileSize).
		Set("FileOffset", session.FileOffset).
		Set("RemoteId", session.RemoteId).
		Set("ReqFileId", session.ReqFileId).
		Where(sq.Eq{"Id": session.Id, "UserId": session.UserId, "ChannelId": session.ChannelId}).
		ToSql()
	if err != nil {
		return errors.Wrap(err, "SqlUploadSessionStore.Update: failed to build query")
	}
	if err := us.writeUploadSession(session, query, args...); err != nil {
		if err == sql.ErrNoRows {
			return store.NewErrNotFound("UploadSession", session.Id)
		}
		return errors.Wrapf(err, "SqlUploadSessionStore.Update: failed to update session with id=%s", session.Id)
	}
	return nil
}

func (us SqlUploadSessionStore) Get(rctx request.CTX, id string) (*model.UploadSession, error) {
	if !model.IsValidId(id) {
		return nil, errors.New("SqlUploadSessionStore.Get: id is not valid")
	}
	query, args, err := us.uploadSessionQuery.
		Where(sq.Eq{"Id": id}).
		ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "SqlUploadSessionStore.Get: failed to build query")
	}
	var session model.UploadSession
	if err := us.DBXFromContext(rctx.Context()).Get(&session, query, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("UploadSession", id)
		}
		return nil, errors.Wrapf(err, "SqlUploadSessionStore.Get: failed to select session with id=%s", id)
	}
	return &session, nil
}

func (us SqlUploadSessionStore) GetForUser(userId string) ([]*model.UploadSession, error) {
	query, args, err := us.uploadSessionQuery.
		Where(sq.Eq{"UserId": userId}).
		OrderBy("CreateAt ASC").
		ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "SqlUploadSessionStore.GetForUser: failed to build query")
	}
	sessions := []*model.UploadSession{}
	if err := us.GetReplica().Select(&sessions, query, args...); err != nil {
		return nil, errors.Wrap(err, "SqlUploadSessionStore.GetForUser: failed to select")
	}
	return sessions, nil
}

// Legacy retention observed the object at path + IncompleteUploadSuffix.
// An append may already have replaced the session's pointer with a managed prefix.
func (us SqlUploadSessionStore) DeleteLegacyImport(rctx request.CTX, id, path string) error {
	return us.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var owner string
		if err := tx.GetContext(ctx, &owner, "SELECT userid FROM uploadsessions WHERE id=$1 AND type=$2 AND path=$3", id, model.UploadTypeImport, path); err == sql.ErrNoRows {
			return nil
		} else if err != nil {
			return err
		}
		if owner != model.UploadNoUserID {
			if err := lockWriteOwners(ctx, tx, []string{owner}); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM uploadsessions WHERE id=$1 AND type=$2 AND path=$3 AND userid=$4", id, model.UploadTypeImport, path, owner)
		return err
	})
}

func (us SqlUploadSessionStore) Delete(id string) error {
	if !model.IsValidId(id) {
		return errors.New("SqlUploadSessionStore.Delete: id is not valid")
	}

	// A committed prefix outlives its session until remote deletion is verified.
	_, err := us.GetMaster().Exec(`WITH removed AS (DELETE FROM uploadsessions WHERE id=$1 RETURNING path,userid)
        UPDATE accountfilewrites w SET state='discarding',previouslylinked=true,generation=generation+1 FROM removed r
        WHERE w.objectkey=r.path AND w.ownerid=r.userid AND w.purpose='session' AND w.state='linked'`, id)
	return err
}

func (us SqlUploadSessionStore) writeUploadSession(session *model.UploadSession, query string, args ...any) error {
	owner := session.UserId
	ids := []string{owner}
	if owner == model.UploadNoUserID {
		ids = nil
	}
	return us.withWriteOwners(nil, ids, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := lockConversationWrites(ctx, tx, []string{session.ChannelId}); err != nil {
			return err
		}
		if err := checkDirectPublish(ctx, tx, []string{session.ChannelId}); err != nil {
			return err
		}
		if err := guardFilePublications(ctx, tx, []string{session.Path, session.Path + ".tmp", session.Path + ".part", session.Path + ".tmp.part"}); err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx, query, args...)
		return changedOne(result, err)
	})
}
