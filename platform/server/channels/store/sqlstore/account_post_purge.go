// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

// PurgePostBatch replays the previous commit's notifications until the caller
// acknowledges its exact token. Cache/WS calls run outside all database locks.
func (s *SqlAccountDeletionStore) PurgePostBatch(r request.CTX, l model.AccountDeletionLease, verified model.AccountFileNamespace, ack string) (*model.AccountPostPurgeBatch, error) {
	if err := s.CheckFileSearchPublication(r, false); err != nil {
		return nil, err
	}
	batch := &model.AccountPostPurgeBatch{}
	err := s.withPurge(r, l, nil, func(ctx context.Context, tx *sqlx.Tx, owner string) error {
		// User locking serializes post workers. Lease renewal/reclaim may still
		// run while this transaction waits for a channel or post.
		type checkpoint struct {
			pending        string
			clean, related bool
		}
		read := func() (checkpoint, error) {
			var c checkpoint
			err := tx.QueryRowContext(ctx, `SELECT COALESCE(data->>'post_batch',''),COALESCE(data->>'post_clean','false')::boolean,
				COALESCE(data->>'post_relations_clean','false')::boolean FROM jobs WHERE id=$1 AND data->>'file_clean'='true'
				AND data->>'file_storage'=$2 AND COALESCE(data->>'file_prefix','')=$3 AND `+supportedDeletionRemote+` AND `+supportedFileSearchSQL,
				l.JobID, verified.StorageID, verified.Prefix).Scan(&c.pending, &c.clean, &c.related)
			return c, err
		}
		initial, err := read()
		if err != nil {
			return err
		}
		lockCheckpoint := func() error {
			if _, err := lockPurgeJob(ctx, tx, l); err != nil {
				return err
			}
			current, err := read()
			if err != nil {
				return err
			}
			if current != initial {
				return store.ErrAccountDeletionConflict
			}
			return nil
		}
		batch.Done = initial.clean
		if pending := initial.pending; pending != "" {
			if err := lockCheckpoint(); err != nil {
				return err
			}
			if err := json.Unmarshal([]byte(pending), batch); err != nil {
				return err
			}
			if ack != batch.Token {
				return nil
			}
			_, err := tx.ExecContext(ctx, `UPDATE jobs SET data=data-'post_batch' WHERE id=$1`, l.JobID)
			*batch = model.AccountPostPurgeBatch{}
			return err
		}
		if batch.Done || ack != "" {
			return nil
		}
		if !initial.related {
			if err := purgePostRelations(ctx, tx, owner, l.JobID, s.importDirectory(), batch); err != nil {
				return err
			}
			if batch.Token == "" {
				if err := lockCheckpoint(); err != nil {
					return err
				}
				return changedOne(tx.ExecContext(ctx, `UPDATE jobs SET data=data||'{"post_relations_clean":"true"}'::jsonb WHERE id=$1`, l.JobID))
			}
		} else if err := purgeOwnedPostRows(ctx, tx, owner, batch); err != nil {
			return err
		}
		if err := lockCheckpoint(); err != nil {
			return err
		}
		if batch.Token == "" {
			batch.Done = true
			return changedOne(tx.ExecContext(ctx, `UPDATE jobs SET data=data||'{"post_clean":"true"}'::jsonb WHERE id=$1 AND `+supportedFileSearchSQL, l.JobID))
		}
		var touched []string
		for _, e := range batch.Posts {
			switch {
			case e.Kind == "anchor" && e.DeleteAt == 0:
				touched = append(touched, e.ID)
			case e.Kind == "delete" && e.RootID != "":
				touched = append(touched, e.RootID)
			}
		}
		if len(touched) > 0 {
			if err := tx.SelectContext(ctx, &batch.Threads, `SELECT id,channelid FROM posts p WHERE id=ANY($1) AND rootid='' AND originalid='' AND deleteat=0
                AND NOT EXISTS(SELECT FROM jobs j WHERE j.type='account_deletion' AND j.data->>'user_id'=p.userid) ORDER BY id`, pq.Array(touched)); err != nil {
				return err
			}
		}
		data, err := json.Marshal(batch)
		if err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, `UPDATE jobs SET data=data||jsonb_build_object('post_batch',$2::text) WHERE id=$1 AND `+supportedFileSearchSQL, l.JobID, string(data)))
	})
	if err != nil {
		return nil, err
	}
	return batch, nil
}

func purgeOwnedPostRows(ctx context.Context, tx *sqlx.Tx, owner string, batch *model.AccountPostPurgeBatch) error {
	// Drain history (including other bylines pointing at an owned original)
	// before anonymizing its author. Then drain replies before their roots.
	var rows []struct{ ID, ChannelID, RootID, OriginalID string }
	if err := tx.SelectContext(ctx, &rows, `SELECT id,channelid,COALESCE(rootid,'') rootid,COALESCE(originalid,'') originalid FROM posts p
        WHERE `+deletionPostAuthor("p", "$1")+` OR (p.originalid<>'' AND EXISTS(SELECT FROM posts o WHERE o.id=p.originalid AND `+deletionPostAuthor("o", "$1")+` AND COALESCE(o.originalid,'')=''))
        ORDER BY (COALESCE(originalid,'')=''),(COALESCE(rootid,'')=''),id LIMIT 128`, owner); err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	batch.Token = model.NewId()
	var ids, channels, roots []string
	for _, p := range rows {
		ids = append(ids, p.ID)
		channels = append(channels, p.ChannelID)
		root := p.RootID
		if root == "" {
			root = p.OriginalID
		}
		if root == "" {
			root = p.ID
		}
		roots = append(roots, root)
	}
	if err := lockPurgePosts(ctx, tx, channels, roots, ids); err != nil {
		return err
	}
	// A concurrent move or historical import may have changed a candidate
	// before the root locks were obtained. Repeat selection from the primary.
	var checked []struct{ ID, ChannelID, RootID, OriginalID string }
	if err := tx.SelectContext(ctx, &checked, `SELECT id,channelid,COALESCE(rootid,'') rootid,COALESCE(originalid,'') originalid FROM posts p
        WHERE id=ANY($1) AND (`+deletionPostAuthor("p", "$2")+` OR (p.originalid<>'' AND EXISTS(SELECT FROM posts o WHERE o.id=p.originalid AND `+deletionPostAuthor("o", "$2")+` AND COALESCE(o.originalid,'')='')))
        ORDER BY (COALESCE(originalid,'')=''),(COALESCE(rootid,'')=''),id`, pq.Array(ids), owner); err != nil {
		return err
	}
	if !slices.Equal(rows, checked) {
		return store.NewErrConflict("Post", nil, "post changed during account purge")
	}
	var anchors []string
	if err := tx.SelectContext(ctx, &anchors, `SELECT p.id FROM posts p WHERE p.id=ANY($1) AND COALESCE(p.rootid,'')='' AND COALESCE(p.originalid,'')=''
        AND (EXISTS(SELECT FROM posts r WHERE r.rootid=p.id AND NOT `+deletionPostAuthor("r", "$2")+` AND COALESCE(r.originalid,'')='')
        OR EXISTS(SELECT FROM drafts d WHERE d.rootid=p.id AND d.channelid=p.channelid AND d.userid<>$2)
        OR EXISTS(SELECT FROM scheduledposts d WHERE d.rootid=p.id AND d.channelid=p.channelid AND d.userid<>$2))`, pq.Array(ids), owner); err != nil {
		return err
	}
	return purgeSelectedPostRows(ctx, tx, ids, channels, roots, anchors, batch)
}

// The channel clock is advanced past both its activity timestamp and every
// post timestamp a reader could have used for its strict "since" cursor.
const purgePostUpdateAt = `COALESCE((SELECT c.lastpostat FROM channels c WHERE c.id=posts.channelid), GREATEST(updateat+1,` + deletionNow + `))`

// Delete only the selected rows and their own derived data. The caller selects
// which root IDs need a content-free anchor under the channel and post locks.
func purgeSelectedPostRows(ctx context.Context, tx *sqlx.Tx, ids, channels, roots, anchors []string, batch *model.AccountPostPurgeBatch) error {
	if anchors == nil {
		anchors = []string{}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE channels c SET lastpostat=GREATEST(c.lastpostat+1,`+deletionNow+`,
		(SELECT max(p.updateat)+1 FROM posts p WHERE p.channelid=c.id))
		WHERE c.id IN (SELECT id FROM channels WHERE id=ANY($1) ORDER BY id FOR NO KEY UPDATE)`, pq.Array(channels)); err != nil {
		return err
	}
	// Keep all query arguments as non-NULL PostgreSQL arrays.
	for _, table := range []string{"reactions", "postacknowledgements", "readreceipts", "postspriority", "persistentnotifications", "postreminders", "temporaryposts"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE postid=ANY($1)`, pq.Array(ids)); err != nil {
			return err
		}
	}
	for _, q := range []string{
		`DELETE FROM translations WHERE objectid=ANY($1) AND COALESCE(objecttype,'post')='post'`,
		`DELETE FROM preferences WHERE category='flagged_post' AND name=ANY($1)`,
		`DELETE FROM propertyvalues WHERE targettype='post' AND targetid=ANY($1)`,
	} {
		if _, err := tx.ExecContext(ctx, q, pq.Array(ids)); err != nil {
			return err
		}
	}
	for _, q := range []string{
		`DELETE FROM threadmemberships WHERE postid=ANY($1) AND NOT(postid=ANY($2))`,
		`DELETE FROM threads WHERE postid=ANY($1) AND NOT(postid=ANY($2))`,
	} {
		if _, err := tx.ExecContext(ctx, q, pq.Array(ids), pq.Array(anchors)); err != nil {
			return err
		}
	}
	var anchorEvents, deleted []model.AccountPostPurgeEvent
	if err := tx.SelectContext(ctx, &anchorEvents, `UPDATE posts SET rootid='',originalid='',userid='',message='',hashtags='',props='{}',fileids='[]',filenames='[]',remoteid=NULL,
        hasreactions=false,ispinned=false,editat=0,type=$2,updateat=`+purgePostUpdateAt+` WHERE id=ANY($1)
        RETURNING id, channelid, rootid, createat, updateat, deleteat,'anchor' AS kind`, pq.Array(anchors), model.PostTypeAccountDeletedRoot); err != nil {
		return err
	}
	if err := tx.SelectContext(ctx, &deleted, `WITH removed AS (DELETE FROM posts WHERE id=ANY($1) AND NOT(id=ANY($2)) RETURNING id,channelid,rootid,createat,updateat,originalid)
        SELECT id,channelid,COALESCE(rootid,'') rootid,COALESCE(createat,0) createat,COALESCE((SELECT c.lastpostat FROM channels c WHERE c.id=removed.channelid),GREATEST(updateat+1,`+deletionNow+`)) updateat,`+deletionNow+` deleteat,'delete' AS kind
        FROM removed WHERE COALESCE(originalid,'')=''`, pq.Array(ids), pq.Array(anchors)); err != nil {
		return err
	}
	batch.Posts = append(batch.Posts, anchorEvents...)
	batch.Posts = append(batch.Posts, deleted...)
	return refreshPurgeThreads(ctx, tx, roots)
}

func lockPurgePosts(ctx context.Context, tx *sqlx.Tx, channels, roots, ids []string) error {
	if _, err := tx.ExecContext(ctx, `SELECT id FROM channels WHERE id=ANY($1) AND type IN ('D','G') ORDER BY id FOR NO KEY UPDATE`, pq.Array(channels)); err != nil {
		return err
	}
	for _, group := range [][]string{roots, ids} {
		if _, err := tx.ExecContext(ctx, `SELECT id FROM posts WHERE id=ANY($1) ORDER BY id FOR UPDATE`, pq.Array(group)); err != nil {
			return err
		}
	}
	return nil
}

func refreshPurgeThreads(ctx context.Context, tx *sqlx.Tx, roots []string) error {
	_, err := tx.ExecContext(ctx, `WITH participants AS (
        SELECT rootid,userid,max(createat) AS lastat,count(*) n FROM posts
        WHERE rootid=ANY($1) AND originalid='' AND deleteat=0 GROUP BY rootid,userid
    ), stats AS (SELECT rootid,sum(n) AS n,max(lastat) AS lastat,jsonb_agg(userid ORDER BY lastat,userid) AS users FROM participants GROUP BY rootid)
    UPDATE threads t SET replycount=COALESCE(s.n,0),lastreplyat=COALESCE(s.lastat,0),participants=COALESCE(s.users,'[]')
    FROM (SELECT DISTINCT unnest($1::text[]) id) r LEFT JOIN stats s ON s.rootid=r.id WHERE t.postid=r.id`, pq.Array(roots))
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE posts SET updateat=`+purgePostUpdateAt+` WHERE id=ANY($1)`, pq.Array(roots))
	return err
}

// Old filenames contain a typed channel/author/folder/name tuple. Require
// the legacy parser and an exact F2 original object in the bound namespace.
const keptFiles = `(SELECT COALESCE(jsonb_agg(x.id ORDER BY x.n),'[]')::text FROM jsonb_array_elements_text(CASE WHEN left(trim(fileids),1)='[' THEN fileids::jsonb ELSE '[]'::jsonb END) WITH ORDINALITY x(id,n) WHERE NOT EXISTS(SELECT FROM account_purge_fi f WHERE f.id=x.id))`

func purgeLegacyPostNames(ctx context.Context, tx *sqlx.Tx, owner, job string, batch *model.AccountPostPurgeBatch) error {
	var rows []struct {
		ID, ChannelID, RootID, TeamID, Peer string
		Filenames                           model.StringArray
	}
	if err := tx.SelectContext(ctx, &rows, `SELECT p.id,p.channelid,COALESCE(p.rootid,'') rootid,COALESCE(c.teamid,'') teamid,COALESCE(dm.bot,'') peer,p.filenames
        FROM posts p JOIN channels c ON c.id=p.channelid LEFT JOIN (`+deletionPinnedBotPeers+`$1) dm ON dm.channel=c.id
        WHERE p.userid IS DISTINCT FROM $1 AND (p.filenames LIKE '%/'||$1||'/%' OR p.filenames LIKE '%/'||dm.bot||'/%') ORDER BY p.id`, owner); err != nil {
		return err
	}
	for _, p := range rows {
		kept := make(model.StringArray, 0, len(p.Filenames))
		for _, name := range p.Filenames {
			author := owner
			if parts := legacyPostedName.FindStringSubmatch(name); len(parts) == 5 && parts[2] == p.Peer {
				author = p.Peer
			}
			slots, err := legacyPostedKeys(p.ChannelID, author, p.TeamID, model.ArrayToJSON([]string{name}))
			if err != nil {
				kept = append(kept, name)
				continue
			}
			var retired bool
			if err = tx.GetContext(ctx, &retired, `SELECT EXISTS(SELECT FROM accountdeletionfileitems i JOIN jobs j ON j.id=i.jobid
                WHERE i.jobid=$1 AND i.done AND i.storageid=j.data->>'file_storage' AND i.slot IN ('original','posted','posted-dm') AND
                (account_file_ref(i.objectkey)=$2 OR ($3='' AND i.objectkey LIKE 'teams/%' AND split_part(i.objectkey,'/',3)='channels'
                AND substring(account_file_ref(i.objectkey) FROM '^teams/[a-z0-9]{26}/(.*)$')=$2)))`, job, slots[0], p.TeamID); err != nil {
				return err
			}
			if !retired {
				kept = append(kept, name)
			}
		}
		if len(kept) == len(p.Filenames) {
			continue
		}
		root := p.RootID
		if root == "" {
			root = p.ID
		}
		if err := lockPurgePosts(ctx, tx, []string{p.ChannelID}, []string{root}, []string{p.ID}); err != nil {
			return err
		}
		var e model.AccountPostPurgeEvent
		if err := tx.GetContext(ctx, &e, `UPDATE posts SET filenames=$2,fileids=`+keptFiles+`,updateat=GREATEST(updateat+1,`+deletionNow+`) WHERE id=$1 AND channelid=$3 AND COALESCE(rootid,'')=$4 AND filenames::jsonb=$5::jsonb
            RETURNING id,channelid,COALESCE(rootid,'') rootid,COALESCE(createat,0) createat,updateat,COALESCE(deleteat,0) deleteat,'refresh' AS kind`, p.ID, kept, p.ChannelID, p.RootID, p.Filenames); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE channels SET lastpostat=GREATEST(lastpostat,$2) WHERE id=$1`, p.ChannelID, e.UpdateAt); err != nil {
			return err
		}
		batch.Posts = []model.AccountPostPurgeEvent{e}
		batch.Token = model.NewId()
		return nil
	}
	return nil
}

// Select only typed FI slots. A detached historical ID may since have been
// reused by an independent owner. The live primary row wins in that case.
const addedAccountPost = `(type IN ('system_add_to_channel','system_add_guest_to_chan','system_add_to_team') AND props->>'addedUserId'=$1)`
const removedAccountPost = `(type IN ('system_remove_from_channel','system_remove_from_team') AND props->>'removedUserId'=$1)`
const accountPostAttribution = addedAccountPost + " OR " + removedAccountPost + ` OR props->>'deleteBy'=$1 OR props->>'ai_generated_by'=$1`

func purgePostRelations(ctx context.Context, tx *sqlx.Tx, owner, job, importDirectory string, batch *model.AccountPostPurgeBatch) error {
	_, err := tx.ExecContext(ctx, `CREATE TEMP TABLE account_purge_fi ON COMMIT DROP AS
        SELECT f.id FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE `+purgeFileOwnerSQL+`=$1
        UNION SELECT i.resourceid FROM accountdeletionfileitems i WHERE i.jobid=$2 AND i.done AND i.slot IN ('original','thumbnail','preview')
        AND NOT EXISTS(SELECT FROM fileinfo f WHERE f.id=i.resourceid)`, owner, job)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE UNIQUE INDEX ON account_purge_fi(id)`); err != nil {
		return err
	}
	// This installation has no reader or producer defining the historical
	// SourcePostIds text encoding. A summary in the same channel needs a
	// proven source before the author's post IDs disappear.
	var unclassifiedRecap bool
	if err := tx.GetContext(ctx, &unclassifiedRecap, unclassifiedDeletionRecap, owner); err != nil {
		return err
	}
	if unclassifiedRecap {
		return store.ErrAccountDeletionConflict
	}
	if err := purgeImportJobReferences(ctx, tx, importDirectory); err != nil {
		return err
	}
	if err := purgeLegacyPostNames(ctx, tx, owner, job, batch); err != nil {
		return err
	}
	if batch.Token != "" {
		return nil
	}
	const hasFile = `EXISTS(SELECT FROM jsonb_array_elements_text(CASE WHEN left(trim(fileids),1)='[' THEN fileids::jsonb ELSE '[]'::jsonb END) x(id) JOIN account_purge_fi f USING(id))`

	var changed []model.AccountPostPurgeEvent
	if err := tx.SelectContext(ctx, &changed, `SELECT id,channelid,COALESCE(rootid,'') rootid,COALESCE(createat,0) createat,COALESCE(updateat,0) updateat,COALESCE(deleteat,0) deleteat
        FROM posts p WHERE p.userid IS DISTINCT FROM $1 AND (`+accountPostAttribution+` OR `+hasFile+` OR EXISTS(SELECT FROM posts preview WHERE preview.id=p.props->>'previewed_post' AND `+deletionPostAuthor("preview", "$1")+`)
        OR EXISTS(SELECT FROM temporaryposts t WHERE t.postid=p.id AND `+hasFile+`) OR EXISTS(SELECT FROM reactions r WHERE r.postid=p.id AND r.userid=$1)
        OR EXISTS(SELECT FROM postacknowledgements a WHERE a.postid=p.id AND a.userid=$1)
        OR EXISTS(SELECT FROM readreceipts a WHERE a.postid=p.id AND a.userid=$1))
        ORDER BY id LIMIT 128`, owner); err != nil {
		return err
	}
	if len(changed) > 0 {
		var ids, roots, channels []string
		for _, p := range changed {
			ids = append(ids, p.ID)
			channel := p.ChannelID
			channels = append(channels, channel)
			root := p.RootID
			if root == "" {
				root = p.ID
			}
			roots = append(roots, root)
		}
		if err := lockPurgePosts(ctx, tx, channels, roots, ids); err != nil {
			return err
		}
		for _, table := range []string{"reactions", "postacknowledgements", "readreceipts"} {
			if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE userid=$1 AND postid=ANY($2)`, owner, pq.Array(ids)); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE temporaryposts SET fileids=`+keptFiles+` WHERE postid=ANY($1) AND `+hasFile, pq.Array(ids)); err != nil {
			return err
		}
		if err := tx.SelectContext(ctx, &batch.Posts, `UPDATE posts SET fileids=`+keptFiles+`,
            message=CASE WHEN `+addedAccountPost+` OR `+removedAccountPost+` THEN '' ELSE message END,
            props=props - (CASE WHEN `+addedAccountPost+` THEN ARRAY['addedUserId','addedUsername'] ELSE '{}'::text[] END
                || CASE WHEN `+removedAccountPost+` THEN ARRAY['removedUserId','removedUsername'] ELSE '{}'::text[] END
                || CASE WHEN props->>'deleteBy'=$1 THEN ARRAY['deleteBy'] ELSE '{}'::text[] END
                || CASE WHEN props->>'ai_generated_by'=$1 THEN ARRAY['ai_generated_by','ai_generated_by_username'] ELSE '{}'::text[] END
                || CASE WHEN EXISTS(SELECT FROM posts o WHERE o.id=posts.props->>'previewed_post' AND `+deletionPostAuthor("o", "$1")+`) THEN ARRAY['previewed_post'] ELSE '{}'::text[] END),
            updateat=GREATEST(updateat+1,`+deletionNow+`),
            hasreactions=EXISTS(SELECT FROM reactions r WHERE r.postid=posts.id AND COALESCE(r.deleteat,0)=0)
            WHERE id=ANY($2) RETURNING id,channelid,COALESCE(rootid,'') rootid,COALESCE(createat,0) createat,updateat,COALESCE(deleteat,0) deleteat,'refresh' AS kind`, owner, pq.Array(ids)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE channels SET lastpostat=GREATEST(lastpostat+1,`+deletionNow+`) WHERE id=ANY($1)`, pq.Array(channels)); err != nil {
			return err
		}
		batch.Token = model.NewId()
		return nil
	}
	for _, table := range []string{"drafts", "scheduledposts"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" d USING ("+deletionPinnedBotPeers+"$1) dm WHERE d.channelid=dm.channel AND d.userid=dm.bot", owner); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE `+table+` SET updateat=GREATEST(updateat+1,`+deletionNow+`),fileids=`+keptFiles+` WHERE `+hasFile); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE temporaryposts SET fileids=`+keptFiles+` WHERE `+hasFile); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE channelbookmarks SET fileinfoid=NULL,updateat=GREATEST(updateat+1,`+deletionNow+`) WHERE fileinfoid IN(SELECT id FROM account_purge_fi)`); err != nil {
		return err
	}
	for _, table := range []string{"drafts", "scheduledposts", "threadmemberships", "postreminders", "readreceipts", "reactions", "postacknowledgements"} {
		if _, err := tx.ExecContext(ctx, `DELETE FROM `+table+` WHERE userid=$1`, owner); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM preferences WHERE userid=$1 AND category='flagged_post'`, owner); err != nil {
		return err
	}
	if err := tx.SelectContext(ctx, &batch.Files, `DELETE FROM fileinfo WHERE id IN(SELECT f.id FROM fileinfo f JOIN account_purge_fi a USING(id) ORDER BY id LIMIT 128)
        RETURNING id,COALESCE(postid,'') AS postid`); err != nil {
		return err
	}
	if len(batch.Files) > 0 {
		batch.Token = model.NewId()
	}
	return nil
}

// PurgeThreadAudience uses the same channel, team and system role scopes as
// HasPermissionToReadChannel. Role schemes, subscriptions, and memberships
// come from the primary before publishing a post-deletion snapshot.
func (s *SqlAccountDeletionStore) PurgeThreadAudience(r request.CTX, postID string, ch *model.Channel, allowPublic bool) ([]*model.ThreadMembership, error) {
	r = store.RequestContextWithMaster(r)
	var followers []struct {
		model.ThreadMembership
		Roles string
	}
	err := s.GetMaster().SelectContext(r.Context(), &followers, `SELECT m.postid,m.userid,m.following,m.lastviewed,m.unreadmentions,u.roles
		FROM threadmemberships m JOIN users u ON u.id=m.userid AND u.deleteat=0
		JOIN posts p ON p.id=m.postid AND p.channelid=$2 AND p.deleteat=0 AND COALESCE(p.rootid,'')='' AND COALESCE(p.originalid,'')=''
		WHERE m.postid=$1 AND m.following ORDER BY m.userid`, postID, ch.Id)
	if err != nil {
		return nil, err
	}
	perms := map[string]*model.Role{}
	var allowed []*model.ThreadMembership
	has := func(names []string, permission string) bool {
		for _, name := range names {
			if role := perms[name]; role != nil && role.DeleteAt == 0 && slices.Contains(role.Permissions, permission) {
				return true
			}
		}
		return false
	}
	// HasPermissionToChannel consults team roles for content only when the
	// ordinary channel lookup recognizes the type. An open board can still
	// grant read_public_channel through its separate public-read fallback.
	teamContent := ch.TeamId != "" && !ch.IsGroupOrDirect() && slices.Contains(messageChannelTypes, ch.Type)
	teamPublic := ch.TeamId != "" && allowPublic
	for i := range followers {
		m := &followers[i]
		systemRoles := strings.Fields(m.Roles)
		var teamRoles []string
		if teamContent || teamPublic {
			team, err := s.Team().GetMember(r, ch.TeamId, m.UserId)
			if err != nil && !store.IsErrNotFound(err) {
				return nil, err
			}
			if team != nil && team.DeleteAt == 0 {
				teamRoles = team.GetRoles()
			}
		}
		memberships, err := s.channelMembershipReadRoles(r, m.UserId, ch.Id, true)
		if err != nil {
			return nil, err
		}
		channelRoles := strings.Fields(memberships[ch.Id])
		var missing []string
		for _, name := range slices.Concat(systemRoles, teamRoles, channelRoles) {
			if _, ok := perms[name]; !ok {
				missing = append(missing, name)
				perms[name] = nil
			}
		}
		if len(missing) > 0 {
			roles, err := s.stores.role.getByNames(s.GetMaster(), missing)
			if err != nil {
				return nil, err
			}
			var schemes []string
			for _, role := range roles {
				if role.SchemeManaged {
					schemes = append(schemes, role.Name)
				}
				perms[role.Name] = role
			}
			if len(schemes) > 0 {
				higher, err := s.stores.role.channelHigherScopedPermissions(s.GetMaster(), schemes)
				if err != nil {
					return nil, err
				}
				for _, name := range schemes {
					if scope := higher[name]; scope != nil {
						perms[name].MergeChannelHigherScopedPermissions(scope)
					}
				}
			}
		}

		content, public := model.PermissionReadChannelContent.Id, model.PermissionReadPublicChannel.Id
		mayReadContent := has(channelRoles, content) || has(systemRoles, content) || (teamContent && has(teamRoles, content))
		mayReadPublic := teamPublic && (has(teamRoles, public) || has(systemRoles, public))
		if mayReadContent || mayReadPublic {
			allowed = append(allowed, &m.ThreadMembership)
		}
	}
	return allowed, nil
}

var unclassifiedDeletionRecap = `SELECT EXISTS(SELECT FROM recapchannels c JOIN recaps r ON r.id=c.recapid
		WHERE r.userid<>$1 AND EXISTS(SELECT FROM posts p WHERE p.channelid=c.channelid AND (` + deletionPostAuthor("p", "$1") + ` OR
        EXISTS(SELECT FROM (` + deletionBotPeers + `) live WHERE live.id=c.channelid AND live.bot=p.userid))))`
