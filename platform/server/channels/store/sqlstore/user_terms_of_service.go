// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"database/sql"

	sq "github.com/builder-shin/orlu/platform/server/third_party/squirrel"
	"github.com/pkg/errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

type SqlUserTermsOfServiceStore struct {
	*SqlStore

	userTermsOfServiceSelectQuery sq.SelectBuilder
}

func newSqlUserTermsOfServiceStore(sqlStore *SqlStore) store.UserTermsOfServiceStore {
	s := SqlUserTermsOfServiceStore{
		SqlStore: sqlStore,
	}

	s.userTermsOfServiceSelectQuery = s.getQueryBuilder().
		Select("UserId", "TermsOfServiceId", "CreateAt").
		From("UserTermsOfService")

	return s
}

func (s SqlUserTermsOfServiceStore) GetByUser(userId string) (*model.UserTermsOfService, error) {
	var userTermsOfService model.UserTermsOfService

	query := s.userTermsOfServiceSelectQuery.
		Where(sq.Eq{"UserId": userId})

	if err := s.GetReplica().GetBuilder(&userTermsOfService, query); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("UserTermsOfService", "userId="+userId)
		}

		return nil, errors.Wrapf(err, "failed to get UserTermsOfService with userId=%s", userId)
	}

	return &userTermsOfService, nil
}

func (s SqlUserTermsOfServiceStore) Save(userTermsOfService *model.UserTermsOfService) (*model.UserTermsOfService, error) {
	userTermsOfService.PreSave()
	if err := userTermsOfService.IsValid(); err != nil {
		return nil, err
	}

	_, err := s.execOwnerWrite(nil, userTermsOfService.UserId, `INSERT INTO UserTermsOfService(UserId, TermsOfServiceId, CreateAt)
		VALUES ($1,$2,$3) ON CONFLICT (userid) DO UPDATE SET TermsOfServiceId=excluded.TermsOfServiceId, CreateAt=excluded.CreateAt`,
		userTermsOfService.UserId, userTermsOfService.TermsOfServiceId, userTermsOfService.CreateAt)
	if err != nil {
		return nil, errors.Wrap(err, "failed to save UserTermsOfService")
	}
	return userTermsOfService, nil
}

func (s SqlUserTermsOfServiceStore) Delete(userId, termsOfServiceId string) error {
	query := `
		DELETE 
		FROM UserTermsOfService 
		WHERE UserId = ? AND TermsOfServiceId = ?
	`
	if _, err := s.GetMaster().Exec(query, userId, termsOfServiceId); err != nil {
		return errors.Wrapf(err, "failed to delete UserTermsOfService with userId=%s and termsOfServiceId=%s", userId, termsOfServiceId)
	}

	return nil
}
