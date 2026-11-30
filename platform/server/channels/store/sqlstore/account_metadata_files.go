// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/builder-shin/orlu/platform/server/channels/store"
)

// F3a already retired and acknowledged the FileInfo rows. Only these
// typed slots can name a retired FI; an extant independent FI wins.
const deletionRetiredFI = `SELECT i.resourceid FROM accountdeletionfileitems i WHERE i.jobid=$1 AND i.done
    AND i.slot IN ('original','thumbnail','preview') AND NOT EXISTS(SELECT FROM fileinfo f WHERE f.id=i.resourceid)`

func purgeFileMetadata(ctx context.Context, tx *sqlx.Tx, owner, job string) error {
	// A late or incorrectly attributed source must never be turned into a
	// successful receipt by discarding its only durable cleanup record.
	var missing bool
	err := tx.GetContext(ctx, &missing, `SELECT EXISTS(SELECT FROM uploadsessions s WHERE s.userid=$1 AND NOT EXISTS(
        SELECT FROM accountdeletionfileitems i WHERE i.jobid=$2 AND i.done AND i.resourceid=s.id AND i.slot='session' AND i.objectkey=s.path))
      OR EXISTS(SELECT FROM accountfilewrites w WHERE w.ownerid=$1 AND NOT EXISTS(
        SELECT FROM accountdeletionfileitems i WHERE i.jobid=$2 AND i.done AND i.slot='linked' AND i.resourceid=w.id AND i.storageid=w.storageid AND i.objectkey=w.objectkey))
      OR EXISTS(SELECT FROM accountlegacyuploadpaths l WHERE l.ownerid=$1 AND NOT EXISTS(
        SELECT FROM accountdeletionfileitems i WHERE i.jobid=$2 AND i.done AND i.slot='previous-prefix' AND i.storageid=l.storageid AND i.objectkey=l.objectkey))
      OR EXISTS(SELECT FROM accountlegacyuploadpaths l CROSS JOIN LATERAL jsonb_array_elements(l.detachedrefs) f WHERE f->>'owner'=$1 AND NOT EXISTS(
        SELECT FROM accountdeletionfileitems i WHERE i.jobid=$2 AND i.done AND i.storageid=l.storageid AND i.resourceid=f->>'id' AND i.slot=f->>'slot' AND i.objectkey=f->>'key'))`, owner, job)
	if err != nil {
		return err
	}
	if missing {
		return store.ErrFileWriteFenced
	}
	// No lifecycle information for independent files, aliases, or another
	// account's outstanding work is erased.
	if _, err := tx.ExecContext(ctx, `DELETE FROM sharedchannelattachments WHERE fileid IN (`+deletionRetiredFI+`)`, job); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE accountfilewrites SET actorid=CASE WHEN actorid=$2 THEN '' ELSE actorid END,
            sourcefileid=CASE WHEN sourceownerid=$2 OR sourcefileid IN (`+deletionRetiredFI+`) THEN '' ELSE sourcefileid END,
            sourceownerid=CASE WHEN sourceownerid=$2 THEN '' ELSE sourceownerid END WHERE
            (state='linked' OR previouslylinked) AND (actorid=$2 OR sourceownerid=$2 OR sourcefileid IN (`+deletionRetiredFI+`))`, job, owner); err != nil {
		return err
	}
	for _, q := range []string{
		`DELETE FROM uploadsessions WHERE userid=$1`,
		`DELETE FROM accountfilewrites WHERE ownerid=$1`,
		`UPDATE accountlegacyuploadpaths l SET detachedrefs=COALESCE((SELECT jsonb_agg(f ORDER BY n) FROM jsonb_array_elements(l.detachedrefs) WITH ORDINALITY j(f,n)
            WHERE (f->>'owner') IS DISTINCT FROM $1),'[]'::jsonb) WHERE l.detachedrefs @> jsonb_build_array(jsonb_build_object('owner',$1::text))`,
		`DELETE FROM accountlegacyuploadpaths WHERE ownerid=$1 AND detachedrefs='[]'::jsonb`,
		`UPDATE accountlegacyuploadpaths SET ownerid=detachedrefs->0->>'owner',scopeid=CASE WHEN scopeid=$1 AND NOT EXISTS(SELECT FROM jsonb_array_elements(detachedrefs) x WHERE x->>'id'=scopeid OR x->>'post'=scopeid) THEN '' ELSE scopeid END
            WHERE ownerid=$1 AND COALESCE(detachedrefs->0->>'owner','')<>''`,
	} {
		if _, err := tx.ExecContext(ctx, q, owner); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM jobs WHERE type='export_users_to_csv' AND data->>'requesting_user_id'=$1 AND EXISTS(
            SELECT FROM accountdeletionfileitems i WHERE i.jobid=$2 AND i.slot='report' AND i.resourceid=jobs.id AND i.done)`, owner, job); err != nil {
		return err
	}
	return nil
}
