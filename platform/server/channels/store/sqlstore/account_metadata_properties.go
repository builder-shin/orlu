// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/builder-shin/orlu/platform/server/channels/store"
)

func purgePropertyMetadata(ctx context.Context, tx *sqlx.Tx, owner, custodian string) error {
	const userFields = "SELECT id FROM propertyfields WHERE targettype='user' AND targetid=$1"
	for _, table := range []string{"propertyoptionedges", "propertyoptions", "propertyvalues"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE fieldid IN ("+userFields+")", owner); err != nil {
			return err
		}
	}
	for _, q := range []string{
		"DELETE FROM propertyfields WHERE targettype='user' AND targetid=$1",
		"DELETE FROM propertyvalues WHERE targettype='user' AND targetid=$1",
		// The report text is tied to a typed reporting_user_id, rather than
		// an arbitrary matching string in the reason or in a user's post.
		`DELETE FROM propertyvalues v USING propertyfields f,propertygroups g WHERE v.fieldid=f.id AND v.groupid=g.id AND f.groupid=g.id
            AND g.name='content_flagging' AND v.targettype='post' AND EXISTS(
            SELECT FROM propertyvalues who JOIN propertyfields wf ON wf.id=who.fieldid WHERE
            who.groupid=v.groupid AND wf.groupid=v.groupid AND who.targetid=v.targetid AND who.targettype=v.targettype AND who.deleteat=v.deleteat AND who.value=to_jsonb($1::text)
            AND ((wf.name='reporting_user_id' AND f.name IN ('reporting_user_id','reporting_reason','reporting_comment','reporting_time'))
            OR (wf.name='actor_user_id' AND f.name IN ('actor_user_id','actor_comment','action_time'))))`,
		`DELETE FROM propertyvalues v USING propertyfields f WHERE f.id=v.fieldid AND f.groupid=v.groupid AND f.type='user' AND v.value=to_jsonb($1::text)`,
		`UPDATE propertyvalues v SET value=v.value-$1::text,updateat=GREATEST(v.updateat+1,` + deletionNow + `) FROM propertyfields f
            WHERE f.id=v.fieldid AND f.groupid=v.groupid AND f.type='multiuser' AND jsonb_typeof(v.value)='array' AND v.value ? $1`,
		`UPDATE propertyvalues SET createdby=CASE WHEN createdby=$1 THEN NULL ELSE createdby END,updatedby=CASE WHEN updatedby=$1 THEN NULL ELSE updatedby END,
            updateat=GREATEST(updateat+1,` + deletionNow + `) WHERE createdby=$1 OR updatedby=$1`,
		`UPDATE propertyfields SET createdby=CASE WHEN createdby=$1 THEN NULL ELSE createdby END,updatedby=CASE WHEN updatedby=$1 THEN NULL ELSE updatedby END,
            updateat=GREATEST(updateat+1,` + deletionNow + `) WHERE createdby=$1 OR updatedby=$1`,
	} {
		if _, err := tx.ExecContext(ctx, q, owner); err != nil {
			return err
		}
	}
	const hasOwner = `attrs->'owners' @> jsonb_build_array(jsonb_build_object('type','user','id',$1::text))`
	const keepOther = `NOT (o @> jsonb_build_object('type','user','id',$1::text))`
	if custodian == "" {
		var needs bool
		if err := tx.GetContext(ctx, &needs, `SELECT EXISTS(SELECT FROM propertyfields WHERE `+hasOwner+` AND NOT EXISTS(SELECT FROM jsonb_array_elements(attrs->'owners') AS a(o) WHERE `+keepOther+`))`, owner); err != nil {
			return err
		}
		if needs {
			return store.ErrAccountDeletionAdminRequired
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE propertyfields SET attrs=jsonb_set(attrs,'{owners}',COALESCE(
        (SELECT jsonb_agg(o ORDER BY n) FROM jsonb_array_elements(attrs->'owners') WITH ORDINALITY a(o,n) WHERE `+keepOther+`),
        (SELECT jsonb_agg(jsonb_set(o,'{id}',to_jsonb($2::text)) ORDER BY n) FROM jsonb_array_elements(attrs->'owners') WITH ORDINALITY a(o,n)))),
        updateat=GREATEST(updateat+1,`+deletionNow+`) WHERE `+hasOwner, owner, custodian)
	return err
}
