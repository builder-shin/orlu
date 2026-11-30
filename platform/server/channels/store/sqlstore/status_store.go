// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"database/sql"
	"fmt"
	"time"

	sq "github.com/builder-shin/orlu/platform/server/third_party/squirrel"
	"github.com/lib/pq"
	"github.com/pkg/errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

type SqlStatusStore struct {
	*SqlStore

	statusSelectQuery sq.SelectBuilder
}

func statusSliceColumns() []string {
	return []string{"UserId", "Status", "Manual", "LastActivityAt", "DNDEndTime", "PrevStatus"}
}

func statusToSlice(st *model.Status) []any {
	return []any{st.UserId, st.Status, st.Manual, st.LastActivityAt, st.DNDEndTime, st.PrevStatus}
}

func newSqlStatusStore(sqlStore *SqlStore) store.StatusStore {
	s := SqlStatusStore{
		SqlStore: sqlStore,
	}

	s.statusSelectQuery = s.getQueryBuilder().
		Select(
			"COALESCE(UserId, '') AS UserId",
			"COALESCE(Status, '') AS Status",
			"COALESCE(Manual, FALSE) AS Manual",
			"COALESCE(LastActivityAt, 0) AS LastActivityAt",
			"COALESCE(DNDEndTime, 0) AS DNDEndTime",
			"COALESCE(PrevStatus, '') AS PrevStatus",
		).
		From("Status")

	return &s
}

func (s SqlStatusStore) SaveOrUpdate(st *model.Status) error {
	query := s.getQueryBuilder().
		Insert("Status").
		Columns(statusSliceColumns()...).
		Values(statusToSlice(st)...)

	query = query.SuffixExpr(sq.Expr("ON CONFLICT (userid) DO UPDATE SET Status = EXCLUDED.Status, Manual = EXCLUDED.Manual, LastActivityAt = EXCLUDED.LastActivityAt, DNDEndTime = EXCLUDED.DNDEndTime, PrevStatus = EXCLUDED.PrevStatus"))

	if _, err := s.execOwnerBuilder(nil, st.UserId, query); err != nil {
		return errors.Wrap(err, "failed to upsert Status")
	}

	return nil
}

func (s SqlStatusStore) SaveOrUpdateMany(statuses map[string]*model.Status) (retErr error) {
	if len(statuses) == 0 {
		return nil
	}

	// If there's only one status, use the existing method
	if len(statuses) == 1 {
		for _, st := range statuses {
			return s.SaveOrUpdate(st)
		}
	}

	statusList := make([]*model.Status, 0, len(statuses))
	for _, st := range statuses {
		statusList = append(statusList, st)
	}

	transaction, err := s.GetMaster().Begin()
	if err != nil {
		return errors.Wrap(err, "begin_transaction")
	}
	defer finalizeTransactionX(transaction, &retErr)
	ownerIDs := make([]string, 0, len(statusList))
	for _, entry := range statusList {
		ownerIDs = append(ownerIDs, entry.UserId)
	}
	if err := transaction.lockWriteOwners(ownerIDs...); err != nil {
		return err
	}

	chunks := chunkSlice(statusList, len(statusSliceColumns()), s.SqlStore.getMaxInsertParams())
	for _, chunk := range chunks {
		query := s.getQueryBuilder().
			Insert("Status").
			Columns(statusSliceColumns()...)
		for _, st := range chunk {
			query = query.Values(statusToSlice(st)...)
		}
		query = query.SuffixExpr(sq.Expr("ON CONFLICT (userid) DO UPDATE SET Status = EXCLUDED.Status, Manual = EXCLUDED.Manual, LastActivityAt = EXCLUDED.LastActivityAt, DNDEndTime = EXCLUDED.DNDEndTime, PrevStatus = EXCLUDED.PrevStatus"))
		if _, err := transaction.ExecBuilder(query); err != nil {
			return errors.Wrap(err, "failed to upsert multiple Status records")
		}
	}

	if err := transaction.Commit(); err != nil {
		return errors.Wrap(err, "commit_transaction")
	}

	return nil
}

func (s SqlStatusStore) Get(userId string) (*model.Status, error) {
	query := s.statusSelectQuery.Where(sq.Eq{"UserId": userId})

	var status model.Status
	if err := s.GetReplica().GetBuilder(&status, query); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("Status", fmt.Sprintf("userId=%s", userId))
		}
		return nil, errors.Wrapf(err, "failed to get Status with userId=%s", userId)
	}
	return &status, nil
}

func (s SqlStatusStore) GetByIds(userIds []string) ([]*model.Status, error) {
	query := s.statusSelectQuery.Where(sq.Eq{"UserId": userIds})

	statuses := []*model.Status{}
	err := s.GetReplica().SelectBuilder(&statuses, query)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find Statuses")
	}

	return statuses, nil
}

func (s SqlStatusStore) UpdateExpiredDNDStatuses() (_ []*model.Status, err error) {
	predicate := sq.And{sq.Eq{"Status": model.StatusDnd}, sq.Gt{"DNDEndTime": 0}, sq.LtOrEq{"DNDEndTime": time.Now().UTC().Unix()}}
	tx, err := s.GetMaster().Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	ids, err := s.maintenanceOwners(tx, s.getSubQueryBuilder().Select("userid").From("status").Where(predicate))
	if err != nil {
		return nil, err
	}
	queryString := s.getQueryBuilder().Update("status").Where(predicate).Where("userid=ANY(?)", pq.Array(ids)).
		Set("Status", sq.Expr("PrevStatus")).
		Set("PrevStatus", model.StatusDnd).
		Set("DNDEndTime", 0).
		Set("Manual", false).
		Suffix("RETURNING *")

	statuses := []*model.Status{}
	err = tx.SelectBuilder(&statuses, queryString)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find Statuses")
	}

	return statuses, tx.Commit()
}

func (s SqlStatusStore) ResetAll() error {
	predicate := sq.And{sq.Eq{"manual": false}, sq.NotEq{"status": model.StatusOffline}}
	tx, err := s.GetMaster().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ids, err := s.maintenanceOwners(tx, s.getSubQueryBuilder().Select("userid").From("status").Where(predicate))
	if err != nil {
		return err
	}
	if _, err := tx.ExecBuilder(s.getQueryBuilder().Update("status").Set("status", model.StatusOffline).Where(predicate).Where("userid=ANY(?)", pq.Array(ids))); err != nil {
		return errors.Wrap(err, "failed to update Statuses")
	}
	return tx.Commit()
}

func (s SqlStatusStore) GetTotalActiveUsersCount() (int64, error) {
	time := model.GetMillis() - (1000 * 60 * 60 * 24)
	query := s.getQueryBuilder().
		Select("COUNT(UserId)").
		From("Status").
		Where(sq.Gt{"LastActivityAt": time})

	var count int64
	err := s.GetReplica().GetBuilder(&count, query)
	if err != nil {
		return count, errors.Wrap(err, "failed to count active users")
	}
	return count, nil
}

func (s SqlStatusStore) UpdateLastActivityAt(userId string, lastActivityAt int64) error {
	builder := s.getQueryBuilder().
		Update("Status").
		Set("LastActivityAt", lastActivityAt).
		Where(sq.Eq{"UserId": userId})

	if _, err := s.execOwnerBuilder(nil, userId, builder); err != nil {
		return errors.Wrapf(err, "failed to update last activity for userId=%s", userId)
	}

	return nil
}
