// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/jmoiron/sqlx"
)

func (s *SqlAccountFileWriteStore) ReportPart(rctx request.CTX, jobID string, part int) (*model.AccountFileWrite, error) {
	return scanFileWrite(s.GetMaster().QueryRowContext(rctx.Context(), "SELECT "+fileWriteFields+" FROM accountfilewrites WHERE fileid=$1 AND reportpart=$2 AND state='linked' AND purpose='report'", jobID, part))
}
func (s *SqlAccountFileWriteStore) LinkReportPart(rctx request.CTX, op *model.AccountFileWrite, part int) error {
	if op.Purpose != model.FilePurposeReport || part < -1 {
		return store.ErrFileWriteFenced
	}
	return s.withWrite(rctx, op, func(ctx context.Context, tx *sqlx.Tx, active bool) error {
		if !active {
			return store.ErrFileWriteFenced
		}
		var valid bool
		if err := tx.GetContext(ctx, &valid, `SELECT type=$3 AND data->>'requesting_user_id'=$2 FROM jobs WHERE id=$1 FOR SHARE`, op.FileID, op.OwnerID, model.JobTypeExportUsersToCSV); err != nil {
			return err
		}
		if !valid {
			return store.ErrFileWriteFenced
		}
		// Worker checkpoints can be retried after a lost response. First linked output wins.
		if err := guardFilePublications(ctx, tx, []string{op.Key}); err != nil {
			return err
		}
		var existing string
		err := tx.GetContext(ctx, &existing, `SELECT id FROM accountfilewrites WHERE fileid=$1 AND ownerid=$2 AND reportpart=$3 AND purpose='report' AND state='linked'`, op.FileID, op.OwnerID, part)
		if err == nil {
			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		return changedOne(tx.ExecContext(ctx, `UPDATE accountfilewrites SET reportpart=$4,state='linked' WHERE id=$1 AND generation=$2 AND ownerid=$3
            AND purpose='report' AND state='stored' AND leaseuntil>clock_timestamp()`, op.ID, op.Generation, op.OwnerID, part))
	})
}
func (s *SqlAccountFileWriteStore) RetireLegacyReportPart(r request.CTX, ns model.AccountFileNamespace, jobID string, part int) ([]string, error) {
	if !model.IsValidId(jobID) || part < 0 {
		return nil, store.ErrFileWriteFenced
	}
	key := fmt.Sprintf("admin_reports/batch_report_%s__%d.csv", jobID, part)
	var keys []string
	err := s.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var owner string
		if err := tx.GetContext(ctx, &owner, "SELECT data->>'requesting_user_id' FROM jobs WHERE id=$1 AND type=$2", jobID, model.JobTypeExportUsersToCSV); err != nil {
			return err
		}
		if err := lockWriteOwners(ctx, tx, []string{owner}); err != nil {
			return err
		}
		if err := lockFileKeys(ctx, tx, []string{key}); err != nil {
			return err
		}
		var valid bool
		if err := tx.GetContext(ctx, &valid, "SELECT data->>'requesting_user_id'=$2 AND type=$3 FROM jobs WHERE id=$1 FOR SHARE", jobID, owner, model.JobTypeExportUsersToCSV); err != nil {
			return err
		}
		if !valid {
			return store.ErrFileWriteFenced
		}
		if err := recordFileRetirement(ctx, tx, ns, key, owner, jobID, []detachedFileSlot{{jobID, owner, "report-chunk", key, "", ""}}); err != nil {
			return err
		}
		return tx.SelectContext(ctx, &keys, "SELECT objectkey FROM accountlegacyuploadpaths WHERE storageid=$1 AND scopeid=$2 ORDER BY objectkey", ns.StorageID, jobID)
	})
	return keys, err
}

func (s *SqlAccountFileWriteStore) RetireReportPart(rctx request.CTX, op *model.AccountFileWrite) error {
	return changedOne(s.GetMaster().ExecContext(rctx.Context(), `UPDATE accountfilewrites SET state='discarding',previouslylinked=true,generation=generation+1
      WHERE id=$1 AND purpose='report' AND state='linked' AND reportpart>=0`, op.ID))
}
func (s *SqlAccountFileWriteStore) PublishReport(rctx request.CTX, op *model.AccountFileWrite, info *model.FileInfo) error {
	info.PreSave()
	if err := info.IsValid(); err != nil {
		return err
	}
	if info.Id != op.FileID || info.Path != op.Key || info.Size != op.Size || info.ChannelId == "" {
		return store.ErrFileWriteFenced
	}
	return s.withWriteOwners(rctx, []string{op.OwnerID, info.CreatorId}, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := lockConversationWrites(ctx, tx, []string{info.ChannelId}); err != nil {
			return err
		}
		var valid bool
		err := tx.GetContext(ctx, &valid, `SELECT EXISTS(SELECT FROM accountfilewrites w JOIN jobs j ON j.id=w.fileid
            JOIN channels c ON c.id=$5 AND c.type='D' AND c.name=$6
            WHERE w.id=$1 AND w.ownerid=$2 AND w.storageid=$7 AND w.state='linked' AND w.reportpart=-1 AND w.purpose='report'
              AND j.id=$3 AND j.type=$4 AND j.data->>'requesting_user_id'=w.ownerid)`, op.ID, op.OwnerID, op.FileID, model.JobTypeExportUsersToCSV, info.ChannelId, model.GetDMNameFromIds(op.OwnerID, info.CreatorId), op.StorageID)
		if err != nil {
			return err
		}
		if !valid {
			return store.ErrFileWriteFenced
		}
		var prior bool
		if err := tx.GetContext(ctx, &prior, "SELECT EXISTS(SELECT FROM fileinfo WHERE id=$1 AND path=$2 AND creatorid=$3 AND channelid=$4 AND deleteat=0)", info.Id, info.Path, info.CreatorId, info.ChannelId); err != nil || prior {
			return err
		}
		return insertManagedFileInfo(ctx, tx, info, op.StorageID)
	})
}
