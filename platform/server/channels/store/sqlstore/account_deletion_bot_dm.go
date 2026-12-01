// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/builder-shin/orlu/platform/server/channels/store"
)

// Keep the channel and its exact bot peer together. Membership rows disappear
// before final notification, and the bot can serve many other conversations.
const deletionBotPeers = `SELECT c.id, b.userid AS bot FROM channels c
	JOIN channelmembers a ON a.channelid=c.id AND a.userid=$1
	JOIN channelmembers peer ON peer.channelid=c.id AND peer.userid<>a.userid
	JOIN bots b ON b.userid=peer.userid
	WHERE c.type='D' AND NOT EXISTS(SELECT FROM channelmembers m WHERE m.channelid=c.id AND m.userid NOT IN(a.userid,b.userid))`

// A legacy FileInfo referenced from two conversations without a canonical post
// or channel has no proof identifying which conversation owns its payload.
const ambiguousDeletionBotFile = `SELECT EXISTS(SELECT FROM (` + deletionBotPeers + `) dm
	JOIN posts src ON src.channelid=dm.id
	CROSS JOIN LATERAL jsonb_array_elements_text(` + safetyFileIDs + `) fid
	JOIN fileinfo f ON f.id=fid AND COALESCE(f.postid,'')='' AND COALESCE(f.channelid,'')=''
	LEFT JOIN posts p ON p.id=f.postid WHERE ` + purgeFileOwnerSQL + `=dm.bot
	AND EXISTS(SELECT FROM posts outside WHERE outside.channelid<>dm.id AND (` + safetyFileIDs + `) ? f.id))`

// A legacy FI can have only loose post references while its item's attachment
// is still pending. Hold its row across the new visibility check, then pin a
// real source post before other-channel AttachToPost can claim that same ID.
func freezeDeletionBotAttachments(ctx context.Context, tx *sqlx.Tx, owner string) error {
	const references = `SELECT src.id AS postid,src.channelid,dm.bot,ref.id FROM (` + deletionBotPeers + `) dm
		JOIN posts src ON src.channelid=dm.id
		CROSS JOIN LATERAL jsonb_array_elements_text(` + safetyFileIDs + `) ref(id)`
	const unbound = `COALESCE(f.postid,'')='' AND COALESCE(f.channelid,'')=''`
	if _, err := tx.ExecContext(ctx, `SELECT f.id FROM fileinfo f WHERE `+unbound+`
		AND f.id IN(SELECT id FROM (`+references+`) refs) ORDER BY f.id FOR UPDATE OF f`, owner); err != nil {
		return err
	}
	var ambiguous bool
	if err := tx.GetContext(ctx, &ambiguous, ambiguousDeletionBotFile, owner); err != nil {
		return err
	}
	if ambiguous {
		return store.ErrAccountDeletionConflict
	}
	_, err := tx.ExecContext(ctx, `WITH candidates AS (
		SELECT DISTINCT ON(f.id) f.id,refs.channelid,refs.postid
		FROM (`+references+`) refs JOIN fileinfo f ON f.id=refs.id LEFT JOIN posts p ON p.id=f.postid
		WHERE `+unbound+` AND `+purgeFileOwnerSQL+`=refs.bot ORDER BY f.id,refs.postid)
		UPDATE fileinfo f SET channelid=c.channelid,postid=c.postid FROM candidates c WHERE c.id=f.id`, owner)
	return err
}

func pinDeletionBotDMs(ctx context.Context, tx *sqlx.Tx, owner, job string) error {
	_, err := tx.ExecContext(ctx, `UPDATE jobs SET data=jsonb_set(data,'{bot_dm_peers}',COALESCE((
		SELECT jsonb_object_agg(id,bot) FROM (`+deletionBotPeers+`) pairs),'{}'::jsonb))
		WHERE id=$2 AND data->>'user_id'=$1 AND NOT data ? 'bot_dm_peers'`, owner, job)
	return err
}

// Restore the same scope for every batch, including after membership cleanup.
const deletionPinnedBotPeers = `SELECT key AS channel,value AS bot FROM jobs j
	CROSS JOIN LATERAL jsonb_each_text(j.data->'bot_dm_peers')
	WHERE j.type='account_deletion' AND j.data->>'user_id'=`

func deletionPostAuthor(alias, owner string) string {
	return "(" + alias + ".userid=" + owner + " OR EXISTS(SELECT FROM (" + deletionPinnedBotPeers + owner +
		") dm WHERE dm.channel=" + alias + ".channelid AND dm.bot=" + alias + ".userid))"
}

// A verified bot attachment enters the ordinary account inventory. Updating the
// payload binding leaves the original post authorship and physical paths intact.
// A known canonical post/channel takes priority over a loose fileids reference.
func bindDeletionBotFiles(ctx context.Context, tx *sqlx.Tx, owner, job string) error {
	if err := pinDeletionBotDMs(ctx, tx, owner, job); err != nil {
		return err
	}
	var present bool
	if err := tx.GetContext(ctx, &present, "SELECT data->'bot_dm_peers'<>'{}'::jsonb FROM jobs WHERE id=$1", job); err != nil || !present {
		return err
	}
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE purge_bot_dm ON COMMIT DROP AS `+deletionPinnedBotPeers+"$1", owner); err != nil {
		return err
	}
	var ambiguous bool
	if err := tx.GetContext(ctx, &ambiguous, ambiguousDeletionBotFile, owner); err != nil {
		return err
	}
	if ambiguous {
		return store.ErrAccountDeletionConflict
	}
	var unfrozen bool
	if err := tx.GetContext(ctx, &unfrozen, `SELECT EXISTS(SELECT FROM purge_bot_dm dm LEFT JOIN channels c ON c.id=dm.channel
		WHERE c.type IS DISTINCT FROM 'D' OR NOT COALESCE(c.props @> '{"account_deletion_read_only":true}',false))`); err != nil {
		return err
	}
	if unfrozen {
		return store.ErrAccountDeletionConflict
	}
	if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE purge_bot_files ON COMMIT DROP AS
		SELECT f.id,dm.bot FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid JOIN purge_bot_dm dm ON
		COALESCE(NULLIF(p.channelid,''),NULLIF(f.channelid,''))=dm.channel
		OR (COALESCE(f.postid,'')='' AND COALESCE(f.channelid,'')='' AND EXISTS(
			SELECT FROM posts bp WHERE bp.channelid=dm.channel AND (`+safetyFileIDs+`) ? f.id)
			AND NOT EXISTS(SELECT FROM posts outside WHERE outside.channelid<>dm.channel AND (`+safetyFileIDs+`) ? f.id))
		WHERE `+purgeFileOwnerSQL+`=dm.bot`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE fileinfo f SET payloadownerid=$1 FROM purge_bot_files targets WHERE f.id=targets.id", owner); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE accountfilewrites w SET ownerid=$1
		WHERE w.purpose IN ('original','copy','session','archive-attachment','alias-repair','report')
		AND (EXISTS(SELECT FROM purge_bot_dm dm WHERE dm.bot=w.ownerid AND dm.channel=w.channelid)
		OR EXISTS(SELECT FROM purge_bot_files f WHERE f.bot=w.ownerid AND f.id=w.fileid)
		OR EXISTS(SELECT FROM uploadsessions u JOIN purge_bot_dm dm ON dm.bot=u.userid AND dm.channel=u.channelid
			WHERE w.ownerid=dm.bot AND w.purpose='session' AND w.fileid=u.id))`, owner); err != nil {
		return err
	}
	// A copy already reserved outside this DM must no longer publish a retired
	// source. Completed independent payloads retain their owner and bytes.
	if _, err := tx.ExecContext(ctx, `UPDATE accountfilewrites w SET sourceownerid=$1 FROM purge_bot_files f
		WHERE w.sourcefileid=f.id AND w.sourceownerid=f.bot`, owner); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `WITH locked AS MATERIALIZED (
		SELECT l.storageid,l.objectkey,l.detachedrefs FROM accountlegacyuploadpaths l
		WHERE EXISTS(SELECT FROM jsonb_array_elements(l.detachedrefs) v
			LEFT JOIN posts p ON p.id=v->>'post'
			JOIN purge_bot_dm dm ON dm.channel=COALESCE(NULLIF(v->>'channel',''),p.channelid) AND dm.bot=v->>'owner')
		ORDER BY l.storageid,l.objectkey FOR UPDATE OF l), refs AS (
		SELECT l.storageid,l.objectkey, jsonb_agg(CASE WHEN dm.channel IS NULL THEN v.item
			ELSE jsonb_set(v.item,'{owner}',to_jsonb($1::text)) END ORDER BY v.n) AS items
		FROM locked l CROSS JOIN LATERAL jsonb_array_elements(l.detachedrefs) WITH ORDINALITY v(item,n)
		LEFT JOIN posts p ON p.id=v.item->>'post'
		LEFT JOIN purge_bot_dm dm ON dm.channel=COALESCE(NULLIF(v.item->>'channel',''),p.channelid)
			AND dm.bot=v.item->>'owner'
		GROUP BY l.storageid,l.objectkey HAVING bool_or(dm.channel IS NOT NULL))
		UPDATE accountlegacyuploadpaths l SET detachedrefs=refs.items,
			ownerid=CASE WHEN EXISTS(SELECT FROM jsonb_array_elements(refs.items) item WHERE item->>'owner'=l.ownerid)
				THEN l.ownerid WHEN EXISTS(SELECT FROM jsonb_array_elements(l.detachedrefs) item WHERE item->>'owner'=l.ownerid)
				THEN $1 ELSE l.ownerid END
		FROM refs WHERE refs.storageid=l.storageid AND refs.objectkey=l.objectkey`, owner); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE uploadsessions u SET userid=$1 FROM purge_bot_dm dm WHERE dm.channel=u.channelid AND dm.bot=u.userid`, owner)
	return err
}

// Check the pinned pairs after the post and file workers and again after the
// final hub acknowledgement. A read-only conversation alone is no cleanup proof.
func verifyDeletionBotDMs(ctx context.Context, tx *sqlx.Tx, owner string) error {
	var remains bool
	err := tx.GetContext(ctx, &remains, `WITH dm AS MATERIALIZED (`+deletionPinnedBotPeers+`$1)
	SELECT EXISTS(SELECT FROM dm WHERE
		EXISTS(SELECT FROM posts p WHERE p.channelid=dm.channel AND p.userid=dm.bot)
		OR EXISTS(SELECT FROM uploadsessions u WHERE u.channelid=dm.channel AND u.userid=dm.bot)
		OR EXISTS(SELECT FROM accountfilewrites w WHERE w.channelid=dm.channel AND w.ownerid=dm.bot AND w.purpose NOT IN ('profile','archive-profile'))
		OR EXISTS(SELECT FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid
			WHERE COALESCE(NULLIF(p.channelid,''),f.channelid)=dm.channel AND `+purgeFileOwnerSQL+`=dm.bot)
		OR EXISTS(SELECT FROM scheduledposts sp WHERE sp.channelid=dm.channel AND sp.userid=dm.bot)
		OR EXISTS(SELECT FROM drafts d WHERE d.channelid=dm.channel AND d.userid=dm.bot))`, owner)
	if err != nil {
		return err
	}
	if remains {
		return store.ErrAccountDeletionConflict
	}
	return nil
}
