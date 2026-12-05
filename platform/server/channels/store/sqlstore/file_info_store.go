// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/pkg/errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/einterfaces"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	sq "github.com/builder-shin/orlu/platform/server/third_party/squirrel"
)

type fileInfoWithChannelID struct {
	Id              string
	CreatorId       string
	PostId          string
	ChannelId       string
	CreateAt        int64
	UpdateAt        int64
	DeleteAt        int64
	Path            string
	ThumbnailPath   string
	PreviewPath     string
	Name            string
	Extension       string
	Size            int64
	MimeType        string
	Width           int
	Height          int
	HasPreviewImage bool
	MiniPreview     *[]byte
	Content         string
	RemoteId        *string
	Archived        bool
}

func (fi fileInfoWithChannelID) ToModel() *model.FileInfo {
	return &model.FileInfo{
		Id:              fi.Id,
		CreatorId:       fi.CreatorId,
		PostId:          fi.PostId,
		ChannelId:       fi.ChannelId,
		CreateAt:        fi.CreateAt,
		UpdateAt:        fi.UpdateAt,
		DeleteAt:        fi.DeleteAt,
		Path:            fi.Path,
		ThumbnailPath:   fi.ThumbnailPath,
		PreviewPath:     fi.PreviewPath,
		Name:            fi.Name,
		Extension:       fi.Extension,
		Size:            fi.Size,
		MimeType:        fi.MimeType,
		Width:           fi.Width,
		Height:          fi.Height,
		HasPreviewImage: fi.HasPreviewImage,
		MiniPreview:     fi.MiniPreview,
		Content:         fi.Content,
		RemoteId:        fi.RemoteId,
	}
}

type SqlFileInfoStore struct {
	*SqlStore
	metrics     einterfaces.MetricsInterface
	queryFields []string
}

func (fs SqlFileInfoStore) ClearCaches() {
}

func newSqlFileInfoStore(sqlStore *SqlStore, metrics einterfaces.MetricsInterface) store.FileInfoStore {
	s := &SqlFileInfoStore{
		SqlStore: sqlStore,
		metrics:  metrics,
	}

	s.queryFields = []string{
		"FileInfo.Id",
		"FileInfo.CreatorId",
		"FileInfo.PostId",
		"COALESCE(FileInfo.ChannelId, '') AS ChannelId",
		"FileInfo.CreateAt",
		"FileInfo.UpdateAt",
		"FileInfo.DeleteAt",
		"FileInfo.Path",
		"FileInfo.ThumbnailPath",
		"FileInfo.PreviewPath",
		"FileInfo.Name",
		"FileInfo.Extension",
		"FileInfo.Size",
		"FileInfo.MimeType",
		"FileInfo.Width",
		"FileInfo.Height",
		"FileInfo.HasPreviewImage",
		"FileInfo.MiniPreview",
		"Coalesce(FileInfo.Content, '') AS Content",
		"Coalesce(FileInfo.RemoteId, '') AS RemoteId",
		"FileInfo.Archived",
	}

	return s
}

const insertFileInfo = `
		INSERT INTO FileInfo
		(Id, CreatorId, PostId, ChannelId, CreateAt, UpdateAt, DeleteAt, Path, ThumbnailPath, PreviewPath,
			Name, Extension, Size, MimeType, Width, Height, HasPreviewImage, MiniPreview, Content, RemoteId)
		VALUES
		(:Id, :CreatorId, :PostId, :ChannelId, :CreateAt, :UpdateAt, :DeleteAt, :Path, :ThumbnailPath, :PreviewPath,
			:Name, :Extension, :Size, :MimeType, :Width, :Height, :HasPreviewImage, :MiniPreview, :Content, :RemoteId)
	`

func fileWriteOwnerIDs(creator string) []string {
	if creator == model.UploadNoUserID || creator == model.BookmarkFileOwner {
		return nil
	}
	return []string{creator}
}

// An attachment may carry only a post ID, and an upsert can encounter an
// existing row. Include each persisted source and the destination in the
// same ordered channel lock set.
func lockFileConversations(ctx context.Context, tx *sqlx.Tx, fileID, postID, channelID string) error {
	var ids []string
	err := tx.SelectContext(ctx, &ids, `SELECT channelid FROM posts WHERE id=$2
		UNION SELECT COALESCE(f.channelid,'') FROM fileinfo f WHERE f.id=$1
		UNION SELECT p.channelid FROM fileinfo f JOIN posts p ON p.id=f.postid WHERE f.id=$1`, fileID, postID)
	if err != nil {
		return err
	}
	return lockConversationWrites(ctx, tx, append(ids, channelID))
}

func (fs SqlFileInfoStore) saveFileInfo(rctx request.CTX, info *model.FileInfo, query string) (*model.FileInfo, error) {
	info.PreSave()
	if err := info.IsValid(); err != nil {
		return nil, err
	}
	err := fs.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var ns *model.AccountFileNamespace
		if fs.fileNamespaceFn != nil {
			var err error
			ns, err = fs.fileNamespaceFn()
			if err != nil {
				return err
			}
		}
		if ns != nil {
			if err := bindFileNamespace(ctx, tx, *ns); err != nil {
				return err
			}
		}
		keys := []string{info.Path}
		if info.ThumbnailPath != "" {
			keys = append(keys, info.ThumbnailPath)
		}
		if info.PreviewPath != "" {
			keys = append(keys, info.PreviewPath)
		}
		if ns != nil {
			for i, key := range keys {
				normalized, err := fileKeyForNamespace(ns.Prefix, key)
				if err != nil {
					return err
				}
				keys[i] = normalized
			}
		}
		ids := []string{info.Id}
		owners, err := legacyFileChangeOwners(ctx, tx, ids, keys)
		if err != nil {
			return err
		}
		owners = append(owners, fileWriteOwnerIDs(info.CreatorId)...)
		if err = lockWriteOwners(ctx, tx, owners); err != nil {
			return err
		}
		if err = rejectInventoryFileChange(ctx, tx, ids, keys); err != nil {
			return err
		}
		if err := lockFileConversations(ctx, tx, info.Id, info.PostId, info.ChannelId); err != nil {
			return err
		}
		if err := checkDirectPublish(ctx, tx, []string{info.ChannelId}); err != nil {
			return err
		}
		if info.PostId != "" {
			if err := lockLivePostTargetsTx(ctx, tx, []string{info.PostId}, info.ChannelId); err != nil {
				return err
			}
		}
		if err := guardFilePublications(ctx, tx, keys); err != nil {
			return err
		}
		after, err := legacyFileChangeOwners(ctx, tx, ids, keys)
		if err != nil {
			return err
		}
		for _, owner := range after {
			if !slices.Contains(owners, owner) {
				return store.ErrFileWriteFenced
			}
		}
		if ns != nil {
			var unpublished bool
			if err := tx.GetContext(ctx, &unpublished, "SELECT EXISTS(SELECT FROM accountfilewrites WHERE storageid=$1 AND objectkey=ANY($2) AND state<>'linked' AND NOT previouslylinked)", ns.StorageID, pq.Array(keys)); err != nil {
				return err
			}
			if unpublished {
				return store.ErrFileWriteFenced
			}
		}
		if err := changedOne(tx.NamedExecContext(ctx, strings.ToLower(query), info)); err != nil {
			return err
		}
		if ns != nil {
			now, err := fs.fileNamespaceFn()
			if err != nil {
				return err
			}
			if now == nil || *now != *ns {
				return store.ErrFileWriteFenced
			}

		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return info, nil
}

func (fs SqlFileInfoStore) Save(rctx request.CTX, info *model.FileInfo) (*model.FileInfo, error) {
	return fs.saveFileInfo(rctx, info, insertFileInfo)
}

func (fs SqlFileInfoStore) GetByIds(ids []string, includeDeleted, allowFromCache, readFromMaster bool) ([]*model.FileInfo, error) {
	db := fs.GetReplica()

	if readFromMaster {
		db = fs.GetMaster()
	}

	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo").
		Where(sq.Eq{"FileInfo.Id": ids}).
		OrderBy("FileInfo.CreateAt DESC")

	if !includeDeleted {
		query = query.Where(sq.Eq{"FileInfo.DeleteAt": 0})
	}

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "file_info_tosql")
	}

	items := []fileInfoWithChannelID{}
	if err := db.Select(&items, queryString, args...); err != nil {
		return nil, errors.Wrap(err, "failed to find FileInfos")
	}
	if len(items) == 0 {
		return nil, nil
	}

	infos := make([]*model.FileInfo, 0, len(items))
	for _, item := range items {
		infos = append(infos, item.ToModel())
	}
	return infos, nil
}

func (fs SqlFileInfoStore) Upsert(rctx request.CTX, info *model.FileInfo) (*model.FileInfo, error) {
	return fs.saveFileInfo(rctx, info, insertFileInfo+` ON CONFLICT (id) DO UPDATE SET
		(updateat,deleteat,path,thumbnailpath,previewpath,name,extension,size,mimetype,width,height,haspreviewimage,minipreview,content,remoteid)=
		(excluded.updateat,excluded.deleteat,excluded.path,excluded.thumbnailpath,excluded.previewpath,excluded.name,excluded.extension,excluded.size,
		 excluded.mimetype,excluded.width,excluded.height,excluded.haspreviewimage,excluded.minipreview,excluded.content,excluded.remoteid)
		WHERE fileinfo.creatorid=excluded.creatorid AND COALESCE(fileinfo.channelid,'')=COALESCE(excluded.channelid,'') AND COALESCE(fileinfo.postid,'')=COALESCE(excluded.postid,'')`)
}

func (fs SqlFileInfoStore) get(id string, fromMaster bool) (*model.FileInfo, error) {
	info := &model.FileInfo{}

	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo").
		Where(sq.Eq{"Id": id}).
		Where(sq.Eq{"DeleteAt": 0})

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "file_info_tosql")
	}

	db := fs.GetReplica()
	if fromMaster {
		db = fs.GetMaster()
	}

	if err := db.Get(info, queryString, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("FileInfo", id)
		}
		return nil, errors.Wrapf(err, "failed to get FileInfo with id=%s", id)
	}
	return info, nil
}

func (fs SqlFileInfoStore) Get(id string) (*model.FileInfo, error) {
	return fs.get(id, false)
}

func (fs SqlFileInfoStore) GetFromMaster(id string) (*model.FileInfo, error) {
	return fs.get(id, true)
}

func (fs SqlFileInfoStore) GetWithOptions(page, perPage int, opt *model.GetFileInfosOptions) ([]*model.FileInfo, error) {
	if perPage < 0 {
		return nil, store.NewErrLimitExceeded("perPage", perPage, "value used in pagination while getting FileInfos")
	} else if page < 0 {
		return nil, store.NewErrLimitExceeded("page", page, "value used in pagination while getting FileInfos")
	}
	if perPage == 0 {
		return nil, nil
	}

	if opt == nil {
		opt = &model.GetFileInfosOptions{}
	}

	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo")

	if len(opt.ChannelIds) > 0 {
		query = query.Where(sq.Eq{"FileInfo.ChannelId": opt.ChannelIds})
	}

	if len(opt.UserIds) > 0 {
		query = query.Where(sq.Eq{"FileInfo.CreatorId": opt.UserIds})
	}

	if opt.Since > 0 {
		query = query.Where(sq.GtOrEq{"FileInfo.CreateAt": opt.Since})
	}

	if !opt.IncludeDeleted {
		query = query.Where("FileInfo.DeleteAt = 0")
	}

	if opt.OnlyEmptyContent {
		query = query.Where("(FileInfo.Content IS NULL OR FileInfo.Content = '')")
	}

	if opt.SortBy == "" {
		opt.SortBy = model.FileinfoSortByCreated
	}
	sortDirection := "ASC"
	if opt.SortDescending {
		sortDirection = "DESC"
	}

	switch opt.SortBy {
	case model.FileinfoSortByCreated:
		query = query.OrderBy("FileInfo.CreateAt " + sortDirection)
	case model.FileinfoSortBySize:
		query = query.OrderBy("FileInfo.Size " + sortDirection)
	default:
		return nil, store.NewErrInvalidInput("FileInfo", "<sortOption>", opt.SortBy)
	}

	query = query.OrderBy("FileInfo.Id ASC") // secondary sort for sort stability

	query = query.Limit(uint64(perPage)).Offset(uint64(perPage * page))

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "file_info_tosql")
	}
	infos := []*model.FileInfo{}
	if err := fs.GetReplica().Select(&infos, queryString, args...); err != nil {
		return nil, errors.Wrap(err, "failed to find FileInfos")
	}
	return infos, nil
}

func (fs SqlFileInfoStore) GetByPath(path string) (*model.FileInfo, error) {
	info := &model.FileInfo{}

	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo").
		Where(sq.Eq{"Path": path}).
		Where(sq.Eq{"DeleteAt": 0}).
		Limit(1)

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "file_info_tosql")
	}

	if err := fs.GetReplica().Get(info, queryString, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("FileInfo", fmt.Sprintf("path=%s", path))
		}

		return nil, errors.Wrapf(err, "failed to get FileInfo with path=%s", path)
	}
	return info, nil
}

func (fs SqlFileInfoStore) InvalidateFileInfosForPostCache(postId string, deleted bool) {
}

func (fs SqlFileInfoStore) GetForPost(postId string, readFromMaster, includeDeleted, allowFromCache bool) ([]*model.FileInfo, error) {
	infos := []*model.FileInfo{}

	dbmap := fs.GetReplica()

	if readFromMaster {
		dbmap = fs.GetMaster()
	}

	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo").
		Where(sq.Eq{"PostId": postId}).
		OrderBy("CreateAt")

	if !includeDeleted {
		query = query.Where("DeleteAt = 0")
	}

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "file_info_tosql")
	}

	if err := dbmap.Select(&infos, queryString, args...); err != nil {
		return nil, errors.Wrapf(err, "failed to find FileInfos with postId=%s", postId)
	}
	return infos, nil
}

func (fs SqlFileInfoStore) GetForUser(userId string) ([]*model.FileInfo, error) {
	infos := []*model.FileInfo{}

	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo").
		Where(sq.Eq{"CreatorId": userId}).
		Where(sq.Eq{"DeleteAt": 0}).
		OrderBy("CreateAt")

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "file_info_tosql")
	}

	if err := fs.GetReplica().Select(&infos, queryString, args...); err != nil {
		return nil, errors.Wrapf(err, "failed to find FileInfos with creatorId=%s", userId)
	}
	return infos, nil
}

func (fs SqlFileInfoStore) AttachToPost(rctx request.CTX, fileId, postId, channelId, creatorId string) error {
	query := fs.getQueryBuilder().
		Update("FileInfo").
		Set("PostId", postId).
		Set("ChannelId", channelId).
		Where(sq.And{
			sq.Eq{"Id": fileId},
			sq.Eq{"PostId": ""},
			sq.Or{
				sq.Eq{"CreatorId": creatorId},
				sq.Eq{"CreatorId": "nouser"},
			},
		})

	queryString, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "file_info_tosql")
	}
	var sqlResult sql.Result
	err = fs.withWriteOwners(rctx, fileWriteOwnerIDs(creatorId), func(ctx context.Context, tx *sqlx.Tx) error {
		if err := lockFileConversations(ctx, tx, fileId, postId, channelId); err != nil {
			return err
		}
		if err := checkDirectPublish(ctx, tx, []string{channelId}); err != nil {
			return err
		}
		if err := lockLivePostTargetsTx(ctx, tx, []string{postId}, channelId); err != nil {
			return err
		}
		var err error
		sqlResult, err = tx.ExecContext(ctx, queryString, args...)
		return err
	})
	if err != nil {
		return errors.Wrapf(err, "failed to update FileInfo with id=%s and postId=%s", fileId, postId)
	}

	count, err := sqlResult.RowsAffected()
	if err != nil {
		return errors.Wrap(err, "unable to retrieve rows affected")
	} else if count == 0 {
		// Could not attach the file to the post
		return store.NewErrInvalidInput("FileInfo", "<id, postId, creatorId>", fmt.Sprintf("<%s, %s, %s>", fileId, postId, creatorId))
	}
	return nil
}

func (fs SqlFileInfoStore) SetContent(rctx request.CTX, info *model.FileInfo, content string) error {
	return fs.updateDerivedFileData(rctx, info, "content=$8", content)
}

func (fs SqlFileInfoStore) SetMiniPreview(rctx request.CTX, info *model.FileInfo, preview []byte) error {
	return fs.updateDerivedFileData(rctx, info, "minipreview=$8", preview)
}

func (fs SqlFileInfoStore) updateDerivedFileData(rctx request.CTX, info *model.FileInfo, assignment string, value any) error {
	owners := fileWriteOwnerIDs(info.CreatorId)
	var actual string
	if err := fs.GetMaster().QueryRowContext(rctx.Context(), "SELECT "+filePayloadOwnerSQL+" FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE f.id=$1", info.Id).Scan(&actual); err != nil {
		return err
	}
	if actual != info.CreatorId {
		owners = append(owners, fileWriteOwnerIDs(actual)...)
	}
	return fs.withWriteOwners(rctx, owners, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := lockFileConversations(ctx, tx, info.Id, info.PostId, info.ChannelId); err != nil {
			return err
		}
		return changedOne(tx.ExecContext(ctx, "UPDATE fileinfo SET "+assignment+` WHERE id=$1 AND creatorid=$2
			AND path=$3 AND thumbnailpath=$4 AND previewpath=$5 AND createat=$6 AND updateat=$7 AND deleteat=0 AND coalesce(channelid,'')=$9 AND coalesce(postid,'')=$10`,
			info.Id, info.CreatorId, info.Path, info.ThumbnailPath, info.PreviewPath, info.CreateAt, info.UpdateAt, value, info.ChannelId, info.PostId))
	})
}

func lockAttachmentPost(ctx context.Context, tx *sqlx.Tx, postID string) error {
	var ids []string
	if err := tx.SelectContext(ctx, &ids, `SELECT channelid FROM posts WHERE id=$1 UNION SELECT COALESCE(channelid,'') FROM fileinfo WHERE postid=$1`, postID); err != nil {
		return err
	}
	return lockConversationWrites(ctx, tx, ids)
}

func (fs SqlFileInfoStore) execAttachmentPostWrite(rctx request.CTX, postID, query string, args ...any) error {
	return fs.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := lockAttachmentPost(ctx, tx, postID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, tx.Rebind(query), args...)
		return err
	})
}

func (fs SqlFileInfoStore) DeleteForPost(rctx request.CTX, postId string) (string, error) {
	if err := fs.execAttachmentPostWrite(rctx, postId,
		`UPDATE
				FileInfo
			SET
				DeleteAt = ?
			WHERE
				PostId = ?`, model.GetMillis(), postId); err != nil {
		return "", errors.Wrapf(err, "failed to update FileInfo with postId=%s", postId)
	}
	return postId, nil
}

func (fs SqlFileInfoStore) DeleteForPostByIds(rctx request.CTX, postId string, fileIDs []string) error {
	query := fs.getQueryBuilder().
		Update("FileInfo").
		Set("DeleteAt", model.GetMillis()).
		Where(sq.Eq{
			"PostId": postId,
			"Id":     fileIDs,
		})

	queryString, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "SqlFileInfoStore.DeleteForPostByIds: failed to generate sql from query")
	}

	if err := fs.execAttachmentPostWrite(rctx, postId, queryString, args...); err != nil {
		return errors.Wrap(err, "SqlFileInfoStore.DeleteForPostByIds: failed to soft delete FileInfo from database")
	}

	return nil
}

func (fs SqlFileInfoStore) PermanentDeleteForPost(rctx request.CTX, postID string) error {
	if err := fs.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var ids []string
		if err := tx.SelectContext(ctx, &ids, "SELECT id FROM fileinfo WHERE postid=$1 ORDER BY id", postID); err != nil {
			return err
		}
		if err := lockLegacyFileChange(ctx, tx, ids, nil, nil); err != nil {
			return err
		}
		if err := lockAttachmentPost(ctx, tx, postID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM fileinfo WHERE id=ANY($1) AND postid=$2", pq.Array(ids), postID)
		return err
	}); err != nil {
		return errors.Wrapf(err, "failed to delete FileInfo with PostId=%s", postID)
	}
	return nil
}

func (fs SqlFileInfoStore) PermanentDelete(rctx request.CTX, fileId string) error {
	return fs.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		if err := lockLegacyFileChange(ctx, tx, []string{fileId}, nil, nil); err != nil {
			return err
		}
		var channelID, postID, postChannelID string
		err := tx.QueryRowContext(ctx, `SELECT COALESCE(f.channelid,''),COALESCE(f.postid,''),COALESCE(p.channelid,'')
			FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid WHERE f.id=$1`, fileId).Scan(&channelID, &postID, &postChannelID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := lockConversationWrites(ctx, tx, []string{channelID, postChannelID}); err != nil {
			return err
		}
		err = changedOne(tx.ExecContext(ctx, `DELETE FROM fileinfo WHERE id=$1 AND COALESCE(channelid,'')=$2 AND COALESCE(postid,'')=$3`, fileId, channelID, postID))
		if !errors.Is(err, store.ErrFileWriteFenced) {
			return err
		}
		// Preserve idempotent deletion when another caller removed the row.
		var exists bool
		if err := tx.GetContext(ctx, &exists, "SELECT EXISTS(SELECT FROM fileinfo WHERE id=$1)", fileId); err != nil {
			return err
		}
		if exists {
			return store.ErrFileWriteFenced
		}
		return nil
	})
}

func (fs SqlFileInfoStore) PermanentDeleteBatch(rctx request.CTX, endTime int64, limit int64) (int64, error) {
	var n int64
	err := fs.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var ids []string
		err := tx.SelectContext(ctx, &ids, `SELECT f.id FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid
            WHERE f.createat<$1 AND f.creatorid<>$2 AND NOT EXISTS(SELECT FROM jobs j
              WHERE j.type='account_deletion' AND j.data->>'user_id'=`+purgeFileOwnerSQL+`)
            AND NOT EXISTS(SELECT FROM accountdeletionfileitems i WHERE i.resourceid=f.id) ORDER BY f.id LIMIT $3`, endTime, model.BookmarkFileOwner, limit)
		if err != nil {
			return err
		}
		if err = lockLegacyFileChange(ctx, tx, ids, nil, nil); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "DELETE FROM fileinfo WHERE id=ANY($1) AND createat<$2 AND creatorid<>$3", pq.Array(ids), endTime, model.BookmarkFileOwner)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	return n, err
}

func (fs SqlFileInfoStore) PermanentDeleteByUser(rctx request.CTX, userId string) (int64, error) {
	var n int64
	err := fs.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var ids []string
		if err := tx.SelectContext(ctx, &ids, "SELECT id FROM fileinfo WHERE creatorid=$1", userId); err != nil {
			return err
		}
		var existing []string
		if err := tx.SelectContext(ctx, &existing, "SELECT id FROM users WHERE id=$1", userId); err != nil {
			return err
		}
		if err := lockLegacyFileChange(ctx, tx, ids, nil, existing); err != nil {
			return err
		}
		if err := rejectBoundWriteOwners(ctx, tx, []string{userId}); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, "DELETE FROM fileinfo WHERE id=ANY($1) AND creatorid=$2", pq.Array(ids), userId)
		if err != nil {
			return err
		}
		n, err = res.RowsAffected()
		return err
	})
	return n, err
}

func (fs SqlFileInfoStore) Search(rctx request.CTX, paramsList []*model.SearchParams, userId, teamId string, page, perPage int) (*model.FileInfoList, error) {
	// Since we don't support paging for DB search, we just return nothing for later pages
	if page > 0 {
		return model.NewFileInfoList(), nil
	}
	if err := model.IsSearchParamsListValid(paramsList); err != nil {
		return nil, err
	}
	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo").
		LeftJoin("Channels as C ON C.Id=FileInfo.ChannelId").
		LeftJoin("ChannelMembers as CM ON C.Id=CM.ChannelId").
		Where(sq.Eq{"FileInfo.DeleteAt": 0}).
		Where(sq.Or{
			sq.Eq{"FileInfo.CreatorId": model.BookmarkFileOwner},
			sq.NotEq{"FileInfo.PostId": ""},
		}).
		Where(sq.Expr("NOT EXISTS (SELECT 1 FROM TemporaryPosts WHERE TemporaryPosts.PostId = FileInfo.PostId)")).
		OrderBy("FileInfo.CreateAt DESC").
		Limit(100)

	if teamId != "" {
		query = query.Where(sq.Or{sq.Eq{"C.TeamId": teamId}, sq.Eq{"C.TeamId": ""}})
	}

	for _, params := range paramsList {
		params.Terms = removeNonAlphaNumericUnquotedTerms(params.Terms, " ")

		if !params.IncludeDeletedChannels {
			query = query.Where(sq.Eq{"C.DeleteAt": 0})
		}

		if !params.SearchWithoutUserId {
			query = query.Where(sq.Eq{"CM.UserId": userId})
		}

		if len(params.InChannels) != 0 {
			query = query.Where(sq.Eq{"C.Id": params.InChannels})
		}

		if len(params.Extensions) != 0 {
			query = query.Where(sq.Eq{"FileInfo.Extension": params.Extensions})
		}

		if len(params.ExcludedExtensions) != 0 {
			query = query.Where(sq.NotEq{"FileInfo.Extension": params.ExcludedExtensions})
		}

		if len(params.ExcludedChannels) != 0 {
			query = query.Where(sq.NotEq{"C.Id": params.ExcludedChannels})
		}

		if len(params.FromUsers) != 0 {
			query = query.Where(sq.Eq{"FileInfo.CreatorId": params.FromUsers})
		}

		if len(params.ExcludedUsers) != 0 {
			query = query.Where(sq.NotEq{"FileInfo.CreatorId": params.ExcludedUsers})
		}

		// handle after: before: on: filters
		if params.OnDate != "" {
			onDateStart, onDateEnd := params.GetOnDateMillis()
			query = query.Where(sq.Expr("FileInfo.CreateAt BETWEEN ? AND ?", strconv.FormatInt(onDateStart, 10), strconv.FormatInt(onDateEnd, 10)))
		} else {
			if params.ExcludedDate != "" {
				excludedDateStart, excludedDateEnd := params.GetExcludedDateMillis()
				query = query.Where(sq.Expr("FileInfo.CreateAt NOT BETWEEN ? AND ?", strconv.FormatInt(excludedDateStart, 10), strconv.FormatInt(excludedDateEnd, 10)))
			}

			if params.AfterDate != "" {
				afterDate := params.GetAfterDateMillis()
				query = query.Where(sq.GtOrEq{"FileInfo.CreateAt": strconv.FormatInt(afterDate, 10)})
			}

			if params.BeforeDate != "" {
				beforeDate := params.GetBeforeDateMillis()
				query = query.Where(sq.LtOrEq{"FileInfo.CreateAt": strconv.FormatInt(beforeDate, 10)})
			}

			if params.ExcludedAfterDate != "" {
				afterDate := params.GetExcludedAfterDateMillis()
				query = query.Where(sq.Lt{"FileInfo.CreateAt": strconv.FormatInt(afterDate, 10)})
			}

			if params.ExcludedBeforeDate != "" {
				beforeDate := params.GetExcludedBeforeDateMillis()
				query = query.Where(sq.Gt{"FileInfo.CreateAt": strconv.FormatInt(beforeDate, 10)})
			}
		}

		terms := params.Terms
		excludedTerms := params.ExcludedTerms

		for _, c := range specialSearchChars {
			terms = strings.Replace(terms, c, " ", -1)
			excludedTerms = strings.Replace(excludedTerms, c, " ", -1)
		}

		// Unlike post message search, filenames commonly have a hyphenated
		// name glued directly to an extension (e.g. "photo-2024.jpg"), which
		// PostgreSQL's parser classifies as an opaque "host"-type token that
		// to_tsquery can never match against a hyphen-preserving compound
		// query. So, unlike post_store.go, hyphens are still replaced with
		// spaces here rather than preserved.
		terms = strings.Replace(terms, "-", " ", -1)
		excludedTerms = strings.Replace(excludedTerms, "-", " ", -1)

		if terms == "" && excludedTerms == "" {
			// we've already confirmed that we have a channel or user to search for
		} else {
			terms = prefixMatchTerms(terms)

			// Parse text for wildcards
			if wildcard, err := regexp.Compile(`\*($| )`); err == nil {
				terms = wildcard.ReplaceAllLiteralString(terms, ":* ")
				excludedTerms = wildcard.ReplaceAllLiteralString(excludedTerms, ":* ")
			}

			excludeClause := ""
			if excludedTerms != "" {
				excludeClause = " & !(" + strings.Join(strings.Fields(excludedTerms), " | ") + ")"
			}

			queryTerms := ""
			if params.OrTerms {
				queryTerms = "(" + strings.Join(strings.Fields(terms), " | ") + ")" + excludeClause
			} else {
				queryTerms = "(" + strings.Join(strings.Fields(terms), " & ") + ")" + excludeClause
			}

			query = query.Where(sq.Or{
				sq.Expr(fmt.Sprintf("to_tsvector('%[1]s', FileInfo.Name) @@  to_tsquery('%[1]s', ?)", fs.pgDefaultTextSearchConfig), queryTerms),
				sq.Expr(fmt.Sprintf("to_tsvector('%[1]s', Translate(FileInfo.Name, '.,-', '   ')) @@  to_tsquery('%[1]s', ?)", fs.pgDefaultTextSearchConfig), queryTerms),
				sq.Expr(fmt.Sprintf("to_tsvector('%[1]s', FileInfo.Content) @@  to_tsquery('%[1]s', ?)", fs.pgDefaultTextSearchConfig), queryTerms),
			})
		}
	}

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "file_info_tosql")
	}

	list := model.NewFileInfoList()

	items := []fileInfoWithChannelID{}
	err = fs.GetSearchReplicaX().Select(&items, queryString, args...)
	if err != nil {
		rctx.Logger().Warn("Query error searching files.", mlog.String("error", trimInput(err.Error())))
		// Don't return the error to the caller as it is of no use to the user. Instead return an empty set of search results.
	} else {
		for _, item := range items {
			info := item.ToModel()
			list.AddFileInfo(info)
			list.AddOrder(info.Id)
		}
	}
	list.MakeNonNil()
	return list, nil
}

func (fs SqlFileInfoStore) CountAll() (int64, error) {
	query := fs.getQueryBuilder().
		Select("num").
		From("file_stats")

	var count int64
	err := fs.GetReplica().GetBuilder(&count, query)
	if err != nil {
		return int64(0), errors.Wrap(err, "failed to count Files")
	}
	return count, nil
}

func (fs SqlFileInfoStore) GetFilesBatchForIndexing(startTime int64, startFileID string, includeDeleted bool, limit int) ([]*model.FileForIndexing, error) {
	files := []*model.FileForIndexing{}

	query := fs.getQueryBuilder().
		Select(fs.queryFields...).
		From("FileInfo").
		Where("(FileInfo.CreateAt, FileInfo.Id) > (?, ?)", startTime, startFileID).
		OrderBy("FileInfo.CreateAt ASC, FileInfo.Id ASC").
		Limit(uint64(limit))

	if !includeDeleted {
		query = query.Where(sq.Eq{"FileInfo.DeleteAt": 0})
	}

	err := fs.GetSearchReplicaX().SelectBuilder(&files, query)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find Files")
	}

	return files, nil
}

func (fs SqlFileInfoStore) GetStorageUsage(_, includeDeleted bool) (int64, error) {
	var query sq.SelectBuilder
	if !includeDeleted {
		query = fs.getQueryBuilder().
			Select("usage").
			From("file_stats")
	} else {
		query = fs.getQueryBuilder().
			Select("COALESCE(SUM(Size), 0)").
			From("FileInfo")
	}

	var size int64
	err := fs.GetReplica().GetBuilder(&size, query)
	if err != nil {
		return int64(0), errors.Wrap(err, "failed to get storage usage")
	}
	return size, nil
}

// GetUptoNSizeFileTime returns the CreateAt time of the last accessible file with a running-total size upto n bytes.
func (fs *SqlFileInfoStore) GetUptoNSizeFileTime(n int64) (int64, error) {
	if n <= 0 {
		return 0, errors.New("n can't be less than 1")
	}

	sizeSubQuery := sq.
		Select("SUM(fi.Size) OVER(ORDER BY CreateAt DESC, fi.Id) RunningTotal", "fi.CreateAt").
		From("FileInfo fi").
		Where(sq.Eq{"fi.DeleteAt": 0})

	builder := fs.getQueryBuilder().
		Select("fi2.CreateAt").
		FromSelect(sizeSubQuery, "fi2").
		Where(sq.LtOrEq{"fi2.RunningTotal": n}).
		OrderBy("fi2.CreateAt").
		Limit(1)

	query, queryArgs, err := builder.ToSql()
	if err != nil {
		return 0, errors.Wrap(err, "GetUptoNSizeFileTime_tosql")
	}

	var createAt int64
	if err := fs.GetReplica().Get(&createAt, query, queryArgs...); err != nil {
		if err == sql.ErrNoRows {
			return 0, store.NewErrNotFound("File", "none")
		}

		return 0, errors.Wrapf(err, "failed to get the File for size upto=%d", n)
	}

	return createAt, nil
}

func (fs SqlFileInfoStore) RestoreForPostByIds(rctx request.CTX, postId string, fileIDs []string) error {
	query := fs.getQueryBuilder().
		Update("FileInfo").
		Set("DeleteAt", 0).
		Where(sq.Eq{
			"PostId": postId,
			"Id":     fileIDs,
		})

	queryString, args, err := query.ToSql()
	if err != nil {
		return errors.Wrap(err, "SqlFileInfoStore.RestoreForPostByIds: failed to generate sql from query")
	}

	return fs.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var owners []string
		if err := tx.SelectContext(ctx, &owners, "SELECT DISTINCT creatorid FROM fileinfo WHERE postid=$1 AND id=ANY($2)", postId, pq.Array(fileIDs)); err != nil {
			return err
		}
		var userIDs []string
		for _, owner := range owners {
			userIDs = append(userIDs, fileWriteOwnerIDs(owner)...)
		}
		if err := lockWriteOwners(ctx, tx, userIDs); err != nil {
			return err
		}
		if err := lockAttachmentPost(ctx, tx, postId); err != nil {
			return err
		}
		args = append(args, pq.Array(owners))
		_, err := tx.ExecContext(ctx, queryString+fmt.Sprintf(" AND creatorid=ANY($%d)", len(args)), args...)
		return err
	})
}

func (fs SqlFileInfoStore) RefreshFileStats() error {
	ctx, cancel := fs.analyticsContext()
	defer cancel()

	// CONCURRENTLY is not used deliberately because as per Postgres docs,
	// not using CONCURRENTLY takes less resources and completes faster
	// at the expense of locking the mat view. Since viewing admin console
	// is not a very frequent activity, we accept the tradeoff to let the
	// refresh happen as fast as possible.
	if _, err := fs.GetMaster().ExecContext(ctx, "REFRESH MATERIALIZED VIEW file_stats"); err != nil {
		return errors.Wrap(err, "error refreshing materialized view file_stats")
	}

	return nil
}

func (fs SqlFileInfoStore) InvalidateFilePaths(fileID, postID string) {}

// The original, author-bound Filenames relation is already a reference to
// these exact bytes. A finished purge can retain B's key when A had a second
// FI at the same path. Converting B's pre-existing reference is safe only
// after every matching removal has finished in this verified namespace.
func guardLegacyFileConversion(ctx context.Context, tx *sqlx.Tx, ns model.AccountFileNamespace, keys []string) error {
	err := guardFilePublications(ctx, tx, keys)
	if !errors.Is(err, store.ErrFileWriteFenced) {
		return err
	}
	var allowed bool
	err = tx.GetContext(ctx, &allowed, `SELECT NOT EXISTS(SELECT FROM accountlegacyuploadpaths l WHERE l.deletedecided
        AND account_file_key(l.objectkey,l.storageprefix)=ANY($1))
        AND NOT EXISTS(SELECT FROM accountdeletionfileitems i JOIN jobs j ON j.id=i.jobid
        WHERE account_file_key(i.objectkey,j.data->>'file_prefix')=ANY($1) AND
        (NOT i.done OR i.storageid<>$2 OR COALESCE(j.data->>'file_prefix','')<>$3 OR COALESCE(j.data->>'file_clean','')<>'true'))`,
		pq.Array(keys), ns.StorageID, ns.Prefix)
	if err != nil {
		return err
	}
	if !allowed {
		return store.ErrFileWriteFenced
	}
	return nil
}

func verifyLegacyFileSlots(ctx context.Context, tx *sqlx.Tx, post *model.Post, files []*model.FileInfo) error {
	parts := strings.Split(files[0].Path, "/")
	if len(parts) != 8 || !model.IsValidId(parts[1]) {
		return store.ErrFileWriteFenced
	}
	team := parts[1]
	var allowed bool
	if err := tx.GetContext(ctx, &allowed, `SELECT EXISTS(SELECT FROM channels c WHERE c.id=$1 AND
        (c.teamid=$2 OR (c.teamid='' AND c.type IN ('D','G') AND EXISTS(SELECT FROM teammembers m JOIN teams t ON t.id=m.teamid
        WHERE m.teamid=$2 AND m.userid=$3 AND m.deleteat=0 AND t.deleteat=0))))`, post.ChannelId, team, post.UserId); err != nil {
		return err
	}
	if !allowed {
		return store.ErrFileWriteFenced
	}
	expected := make(map[string][]string)
	for _, name := range post.Filenames {
		slots, err := legacyPostedKeys(post.ChannelId, post.UserId, team, model.ArrayToJSON([]string{name}))
		if err != nil {
			return err
		}
		expected[slots[0]] = slots
	}
	for _, f := range files {
		slots := expected[f.Path]
		if len(slots) == 0 || f.CreateAt != post.CreateAt || f.Name != path.Base(f.Path) {
			return store.ErrFileWriteFenced
		}
		if len(slots) == 1 && (f.PreviewPath != "" || f.ThumbnailPath != "") || len(slots) == 3 && (f.PreviewPath != slots[1] || f.ThumbnailPath != slots[2]) {
			return store.ErrFileWriteFenced
		}
		delete(expected, f.Path)
	}
	if len(expected) != 0 {
		return store.ErrFileWriteFenced
	}
	return nil
}

// CommitLegacyPostFiles changes only the attachment relation of the locked post.
// A failed remote confirmation rolls back every FI inserted in this conversion.
func (fs SqlFileInfoStore) CommitLegacyPostFiles(r request.CTX, post *model.Post, files []*model.FileInfo, ns model.AccountFileNamespace, exists model.AccountFileExists) ([]*model.FileInfo, error) {
	if len(files) == 0 || exists == nil || fs.fileNamespaceFn == nil {
		return nil, store.ErrFileWriteFenced
	}
	var saved []*model.FileInfo
	err := fs.withWriteOwners(r, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		actual, err := fs.fileNamespaceFn()
		if err != nil {
			return err
		}
		if actual == nil || *actual != ns {
			return store.ErrFileWriteFenced
		}
		if err = bindFileNamespace(ctx, tx, ns); err != nil {
			return err
		}
		var keys []string
		for _, f := range files {
			f.PreSave()
			if err := f.IsValid(); err != nil {
				return err
			}
			if f.CreatorId != post.UserId || f.PostId != post.Id || f.ChannelId != post.ChannelId {
				return store.ErrFileWriteFenced
			}
			for _, raw := range fileSlotKeys(f) {
				if raw != "" {
					k, err := fileKeyForNamespace(ns.Prefix, raw)
					if err != nil {
						return err
					}
					keys = append(keys, k)
				}
			}
		}
		owners, err := fileOwnersForKeys(ctx, tx, keys)
		if err != nil {
			return err
		}
		owners = append(owners, post.UserId)
		if err = lockWriteOwners(ctx, tx, owners); err != nil {
			return err
		}
		if post.OriginalId != "" {
			return store.ErrFileWriteFenced
		}
		// This conversion only normalizes an existing attachment relation.
		// Serialize with readonly activation, then validate the old relation
		// before allowing the metadata-only update on an archived DM.
		if _, err := lockedReadOnlyConversations(ctx, tx, []string{post.ChannelId}); err != nil {
			return err
		}
		if post.RootId != "" {
			var root string
			if err := tx.GetContext(ctx, &root, `SELECT id FROM posts WHERE id=$1 AND channelid=$2 AND rootid='' AND originalid='' AND deleteat=0 FOR UPDATE`, post.RootId, post.ChannelId); err != nil {
				return err
			}
		}
		var original, ids model.StringArray
		var previousUpdate int64
		err = tx.QueryRowContext(ctx, "SELECT filenames,fileids,updateat FROM posts WHERE id=$1 AND channelid=$2 AND userid=$3 AND COALESCE(rootid,'')=$4 AND COALESCE(originalid,'')='' AND deleteat=0 AND createat=$5 FOR UPDATE", post.Id, post.ChannelId, post.UserId, post.RootId, post.CreateAt).Scan(&original, &ids, &previousUpdate)
		if err != nil {
			return err
		}
		if !slices.Equal(original, post.Filenames) || !slices.Equal(ids, post.FileIds) {
			return store.ErrFileWriteFenced
		}
		if err = verifyLegacyFileSlots(ctx, tx, post, files); err != nil {
			return err
		}
		if err = guardLegacyFileConversion(ctx, tx, ns, keys); err != nil {
			return err
		}
		now, err := fileOwnersForKeys(ctx, tx, keys)
		if err != nil {
			return err
		}
		for _, u := range now {
			if !slices.Contains(owners, u) {
				return store.ErrFileWriteFenced
			}
		}
		var existing []*model.FileInfo
		err = tx.SelectContext(ctx, &existing, "SELECT "+strings.Join(fs.queryFields, ",")+" FROM fileinfo WHERE postid=$1 AND deleteat=0 FOR UPDATE", post.Id)
		if err != nil {
			return err
		}
		byPath := map[string]*model.FileInfo{}
		for _, f := range existing {
			if byPath[f.Path] != nil {
				return store.ErrFileWriteFenced
			}
			byPath[f.Path] = f
		}
		for _, f := range files {
			keep, err := survivingPostedFile(ctx, tx, "", f.Path, post.Id)
			if err != nil {
				return err
			}
			if !keep {
				return store.ErrFileWriteFenced
			}
			ok, err := exists(f.Path)
			if err != nil {
				return err
			}
			if !ok {
				return store.ErrFileWriteFenced
			}
			if prior := byPath[f.Path]; prior != nil {
				if prior.CreatorId != f.CreatorId || prior.ChannelId != f.ChannelId || prior.Size != f.Size || prior.Name != f.Name || prior.ThumbnailPath != f.ThumbnailPath || prior.PreviewPath != f.PreviewPath {
					return store.ErrFileWriteFenced
				}
				// A pre-251 partial save can have no storage binding. Bind it
				// only after checking the current post relation and remote object.
				if err = changedOne(tx.ExecContext(ctx, "UPDATE fileinfo SET storageid=$2 WHERE id=$1 AND COALESCE(storageid,$2)=$2", prior.Id, ns.StorageID)); err != nil {
					return err
				}
				f = prior
			} else if err = insertFileInfoWithStorage(ctx, tx, f, ns.StorageID); err != nil {
				return err
			}
			byPath[f.Path] = f
			saved = append(saved, f)
			if !slices.Contains(ids, f.Id) {
				ids = append(ids, f.Id)
			}
		}
		actual, err = fs.fileNamespaceFn()
		if err != nil {
			return err
		}
		if actual == nil || *actual != ns {
			return store.ErrFileWriteFenced
		}
		var updatedAt int64
		if err = tx.QueryRowContext(ctx, "UPDATE posts SET filenames='[]',fileids=$2,updateat=GREATEST(updateat+1,$3) WHERE id=$1 RETURNING updateat", post.Id, ids, model.GetMillis()).Scan(&updatedAt); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE channels SET lastpostat=GREATEST(lastpostat,$2) WHERE id=$1", post.ChannelId, updatedAt); err != nil {
			return err
		}
		if post.RootId != "" {
			if _, err = tx.ExecContext(ctx, "UPDATE posts SET updateat=GREATEST(updateat,$2) WHERE id=$1", post.RootId, updatedAt); err != nil {
				return err
			}
		}
		// Normalizing the same verified file relation changes the sync clock,
		// but is not an edit of the reported content. Preserve the intake version.
		if _, err = tx.ExecContext(ctx, `UPDATE safetyreports SET normalizedupdateat=$4
			WHERE id IN (SELECT id FROM safetyreports WHERE postid=$1 AND targetid=$2
			AND COALESCE(NULLIF(normalizedupdateat,0),reportedupdateat)=$3 ORDER BY id FOR UPDATE)`,
			post.Id, post.UserId, previousUpdate, updatedAt); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (fs SqlFileInfoStore) FlushRetiredFile(r request.CTX, fileID, postID string) error { return nil }
