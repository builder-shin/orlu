// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

// An incoming hook executes as its owner. A public destination has no
// owner-specific read check; a marked DM/GM rejects every future post. For
// private destinations require a positive explicit or unschemed membership
// grant. Custom scheme inheritance requires separate preflight evidence.
func purgeSharedMetadata(ctx context.Context, tx *sqlx.Tx, user *model.User, custodian string) error {
	owner := user.Id
	if err := checkDeletionOutgoingHooks(ctx, tx, owner); err != nil {
		return err
	}
	if custodian == "" {
		var owned bool
		if err := tx.GetContext(ctx, &owned, "SELECT EXISTS(SELECT FROM outgoingwebhooks WHERE creatorid=$1)", owner); err != nil {
			return err
		}
		if owned {
			return store.ErrAccountDeletionAdminRequired
		}
	} else if _, err := tx.ExecContext(ctx, "UPDATE outgoingwebhooks SET creatorid=$2,updateat="+deletionNow+" WHERE creatorid=$1 AND deleteat>0", owner, custodian); err != nil {
		return err
	}
	var unsafe bool
	if err := tx.GetContext(ctx, &unsafe, `SELECT EXISTS(SELECT FROM incomingwebhooks h LEFT JOIN channels c ON c.id=h.channelid WHERE h.userid=$1 AND h.deleteat=0
        AND (c.id IS NULL OR NOT COALESCE((c.type='O' AND c.teamid=h.teamid)
          OR (c.type IN ('D','G') AND c.props @> '{"account_deletion_read_only":true}')
          OR (c.type='P' AND c.teamid=h.teamid AND EXISTS(SELECT FROM channelmembers m JOIN teams t ON t.id=c.teamid
             JOIN roles r ON r.deleteat=0 AND (
               (NOT r.schememanaged AND r.name NOT IN ('channel_user','channel_guest','channel_admin') AND r.name=ANY(string_to_array(m.roles,' '))) OR
               (COALESCE(c.schemeid,'')='' AND COALESCE(t.schemeid,'')='' AND
                ((r.name='channel_user' AND (m.schemeuser OR r.name=ANY(string_to_array(m.roles,' ')))) OR
                 (r.name='channel_guest' AND (m.schemeguest OR r.name=ANY(string_to_array(m.roles,' ')))) OR
                 (r.name='channel_admin' AND (m.schemeadmin OR r.name=ANY(string_to_array(m.roles,' ')))))))
             WHERE m.userid=h.userid AND m.channelid=c.id AND 'read_channel_content'=ANY(string_to_array(r.permissions,' ')))),
          false)))`, owner); err != nil {
		return err
	}
	if unsafe {
		return store.ErrAccountDeletionConflict
	}
	for _, res := range []struct{ table, col string }{{"bots", "ownerid"}, {"commands", "creatorid"}, {"incomingwebhooks", "userid"}, {"channelbookmarks", "ownerid"}} {
		if custodian == "" {
			var live bool
			if err := tx.GetContext(ctx, &live, "SELECT EXISTS(SELECT FROM "+res.table+" WHERE "+res.col+"=$1 AND COALESCE(deleteat,0)=0)", owner); err != nil {
				return err
			}
			if live {
				return store.ErrAccountDeletionAdminRequired
			}
		}
		scope := ""
		if res.table == "incomingwebhooks" {
			scope = ",channellocked=true,custodyrestricted=true"
		}
		if _, err := tx.ExecContext(ctx, "UPDATE "+res.table+" SET "+res.col+"=$2,updateat=GREATEST(COALESCE(updateat,0)+1,"+deletionNow+")"+scope+" WHERE "+res.col+"=$1", owner, custodian); err != nil {
			return err
		}
	}
	for _, v := range []struct{ table, col string }{{"emoji", "creatorid"}, {"termsofservice", "userid"}, {"views", "creatorid"},
		{"channeljoinrequests", "reviewedby"}, {"healthfindings", "mutedby"}} {
		if _, err := tx.ExecContext(ctx, "UPDATE "+v.table+" SET "+v.col+"='' WHERE "+v.col+"=$1", owner); err != nil {
			return err
		}
	}
	return nil
}

func checkDeletionOutgoingHooks(ctx context.Context, tx *sqlx.Tx, owner string) error {
	var blocked bool
	if err := tx.GetContext(ctx, &blocked, "SELECT $1::text IN ("+deletionOutgoingHookOwners+")", owner); err != nil {
		return err
	}
	if blocked {
		return store.ErrAccountDeletionConflict
	}
	return nil
}
