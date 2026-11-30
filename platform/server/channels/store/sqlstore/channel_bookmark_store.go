// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"slices"
	"strconv"

	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/channels/utils"
	"github.com/builder-shin/orlu/platform/server/public/model"
	sq "github.com/builder-shin/orlu/platform/server/third_party/squirrel"
)

type SqlChannelBookmarkStore struct {
	*SqlStore
}

func newSqlChannelBookmarkStore(sqlStore *SqlStore) store.ChannelBookmarkStore {
	return &SqlChannelBookmarkStore{sqlStore}
}

func bookmarkWithFileInfoSliceColumns() []string {
	return []string{
		"cb.Id",
		"cb.OwnerId",
		"cb.ChannelId",
		"COALESCE(cb.FileInfoId, '') AS FileInfoId",
		"cb.CreateAt",
		"cb.UpdateAt",
		"cb.DeleteAt",
		"cb.DisplayName",
		"cb.SortOrder",
		"cb.LinkUrl",
		"cb.ImageUrl",
		"cb.Emoji",
		"cb.Type",
		"COALESCE(cb.TargetId, '') as TargetId",
		"COALESCE(cb.OriginalId, '') as OriginalId",
		"COALESCE(fi.Id, '') as FileId",
		"COALESCE(fi.Name, '') as FileName",
		"COALESCE(fi.Extension, '') as Extension",
		"COALESCE(fi.Size, 0) as Size",
		"COALESCE(fi.MimeType, '') as MimeType",
		"COALESCE(fi.Width, 0) as Width",
		"COALESCE(fi.Height, 0) as Height",
		"COALESCE(fi.HasPreviewImage, false) as HasPreviewImage",
		"COALESCE(fi.MiniPreview, '') as MiniPreview",
	}
}

func (s *SqlChannelBookmarkStore) ErrorIfBookmarkFileInfoAlreadyAttached(fileId string, channelId string) error {
	existingQuery := s.getSubQueryBuilder().
		Select("FileInfoId").
		From("ChannelBookmarks").
		Where(sq.And{
			sq.Eq{"FileInfoId": fileId},
			sq.Eq{"DeleteAt": 0},
		})

	alreadyAttachedQuery := s.getQueryBuilder().
		Select("COUNT(*)").
		From("FileInfo").
		Where(sq.Or{
			sq.Expr("Id IN (?)", existingQuery),
			sq.And{
				sq.Eq{"Id": fileId},
				sq.Or{
					sq.NotEq{"PostId": ""},
					sq.NotEq{"CreatorId": model.BookmarkFileOwner},
					sq.NotEq{"ChannelId": channelId},
					sq.NotEq{"DeleteAt": 0},
				},
			},
		})

	var attached int64
	err := s.GetReplica().GetBuilder(&attached, alreadyAttachedQuery)
	if err != nil {
		return errors.Wrap(err, "unable_to_save_channel_bookmark")
	}

	if attached > 0 {
		return store.NewErrInvalidInput("ChannelBookmarks", "FileInfoId", fileId)
	}

	return nil
}

func (s *SqlChannelBookmarkStore) Get(Id string, includeDeleted bool) (*model.ChannelBookmarkWithFileInfo, error) {
	query := s.getQueryBuilder().
		Select(bookmarkWithFileInfoSliceColumns()...).
		From("ChannelBookmarks cb").
		LeftJoin("FileInfo fi ON cb.FileInfoId = fi.Id").
		Where(sq.Eq{"cb.Id": Id})

	if !includeDeleted {
		query = query.Where(sq.Eq{"cb.DeleteAt": 0})
	}

	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "channel_bookmark_getforchanneltsince_tosql")
	}

	bookmark := model.ChannelBookmarkAndFileInfo{}

	if err := s.GetReplica().Get(&bookmark, queryString, args...); err != nil {
		return nil, store.NewErrNotFound("ChannelBookmark", Id)
	}

	return bookmark.ToChannelBookmarkWithFileInfo(), nil
}

func (s *SqlChannelBookmarkStore) Save(bookmark *model.ChannelBookmark, increaseSortOrder bool) (b *model.ChannelBookmarkWithFileInfo, err error) {
	bookmark.PreSave()
	if err := bookmark.IsValid(); err != nil {
		return nil, err
	}

	transaction, err := s.beginAdminChange(bookmark.OwnerId)
	if err != nil {
		return nil, err
	}
	defer finalizeTransactionX(transaction, &err)

	refs, err := attachmentOwners(transaction, []string{bookmark.FileId})
	if err != nil {
		return nil, err
	}
	if err := transaction.lockWriteOwners(append(refs, bookmark.OwnerId)...); err != nil {
		return nil, err
	}

	if err := transaction.lockConversationWrites(bookmark.ChannelId); err != nil {
		return nil, err
	}
	var currentBookmarksCount int64
	query := s.getQueryBuilder().
		Select("COUNT(*) as count").
		From("ChannelBookmarks").
		Where(sq.Eq{"ChannelId": bookmark.ChannelId, "DeleteAt": 0})
	err = transaction.GetBuilder(&currentBookmarksCount, query)
	if err != nil {
		return nil, errors.Wrap(err, "failed while getting the count of ChannelBookmarks")
	}

	if currentBookmarksCount >= model.MaxBookmarksPerChannel {
		return nil, store.NewErrLimitExceeded("bookmarks_per_channel", int(currentBookmarksCount), "channelId="+bookmark.ChannelId)
	}

	if bookmark.FileId != "" {
		err = s.ErrorIfBookmarkFileInfoAlreadyAttached(bookmark.FileId, bookmark.ChannelId)
		if err != nil {
			return nil, errors.Wrap(err, "unable_to_save_channel_bookmark")
		}
	}

	if increaseSortOrder {
		var sortOrder int64
		query := s.getQueryBuilder().
			Select("COALESCE(MAX(SortOrder), -1) as SortOrder").
			From("ChannelBookmarks").
			Where(sq.Eq{"ChannelId": bookmark.ChannelId, "DeleteAt": 0})

		err = transaction.GetBuilder(&sortOrder, query)
		if err != nil {
			return nil, errors.Wrap(err, "failed while getting the sortOrder from ChannelBookmarks")
		}
		bookmark.SortOrder = sortOrder + 1
	}

	targetID := any(bookmark.TargetId)
	if bookmark.TargetId == "" {
		targetID = nil
	}

	sql, args, sqlErr := s.getQueryBuilder().
		Insert("ChannelBookmarks").
		Columns("Id", "CreateAt", "UpdateAt", "DeleteAt", "ChannelId", "OwnerId", "FileInfoId", "DisplayName", "SortOrder", "LinkUrl", "ImageUrl", "Emoji", "Type", "TargetId").
		Values(bookmark.Id, bookmark.CreateAt, bookmark.UpdateAt, bookmark.DeleteAt, bookmark.ChannelId, bookmark.OwnerId, bookmark.FileId, bookmark.DisplayName, bookmark.SortOrder, bookmark.LinkUrl, bookmark.ImageUrl, bookmark.Emoji, bookmark.Type, targetID).
		ToSql()

	if sqlErr != nil {
		return nil, errors.Wrap(err, "insert_channel_bookmark_to_sql")
	}

	if _, insertErr := transaction.Exec(sql, args...); insertErr != nil {
		return nil, errors.Wrap(insertErr, "unable_to_save_channel_bookmark")
	}

	var fileInfo model.FileInfo
	if bookmark.FileId != "" {
		query, args, queryErr := s.getQueryBuilder().
			Select("Id, Name, Extension, Size, MimeType, Width, Height, HasPreviewImage, MiniPreview").
			From("FileInfo").
			Where(sq.Eq{"Id": bookmark.FileId}).
			ToSql()
		if queryErr != nil {
			return nil, errors.Wrap(queryErr, "channel_bookmark_get_file_info_to_sql")
		}
		if queryErr = transaction.Get(&fileInfo, query, args...); queryErr != nil {
			return nil, errors.Wrap(queryErr, "unable_to_get_channel_bookmark_file_info")
		}
	}

	err = commitAdminChange(transaction)
	return bookmark.ToBookmarkWithFileInfo(&fileInfo), err
}

func (s *SqlChannelBookmarkStore) Update(bookmark *model.ChannelBookmark) error {
	bookmark.PreUpdate()
	if err := bookmark.IsValid(); err != nil {
		return err
	}

	targetID := any(bookmark.TargetId)
	if bookmark.TargetId == "" {
		targetID = nil
	}

	query, args, err := s.getQueryBuilder().
		Update("ChannelBookmarks").
		Set("DisplayName", bookmark.DisplayName).
		Set("SortOrder", bookmark.SortOrder).
		Set("LinkUrl", bookmark.LinkUrl).
		Set("ImageUrl", bookmark.ImageUrl).
		Set("Emoji", bookmark.Emoji).
		Set("FileInfoId", bookmark.FileId).
		Set("TargetId", targetID).
		Set("UpdateAt", bookmark.UpdateAt).
		Where(sq.Eq{
			"Id": bookmark.Id, "OwnerId": bookmark.OwnerId, "ChannelId": bookmark.ChannelId,
			"DeleteAt": 0,
		}).
		ToSql()
	if err != nil {
		return errors.Wrap(err, "channel_bookmark_update_tosql")
	}

	var res sql.Result
	err = s.withWriteOwners(nil, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		db := s.GetMaster()
		refs, err := attachmentOwners(newSqlxTxWrapper(tx, db.queryTimeout, db.trace, db), []string{bookmark.FileId})
		if err != nil {
			return err
		}
		if err = lockWriteOwners(ctx, tx, append(refs, bookmark.OwnerId)); err != nil {
			return err
		}
		if err := lockConversationWrites(ctx, tx, []string{bookmark.ChannelId}); err != nil {
			return err
		}
		// A detached file bookmark may be reactivated only with a live,
		// unused bookmark upload in this channel. Lock the FI against another
		// reactivation or a concurrent retirement before changing the pointer.
		if bookmark.Type == model.ChannelBookmarkFile {
			var previous string
			if err := tx.GetContext(ctx, &previous, "SELECT COALESCE(fileinfoid,'') FROM channelbookmarks WHERE id=$1 AND ownerid=$2 AND channelid=$3 AND deleteat=0 FOR UPDATE", bookmark.Id, bookmark.OwnerId, bookmark.ChannelId); err != nil {
				return err
			}
			if previous != bookmark.FileId {
				var fileID string
				if err := tx.GetContext(ctx, &fileID, "SELECT id FROM fileinfo WHERE id=$1 AND channelid=$2 AND creatorid=$3 AND COALESCE(postid,'')='' AND deleteat=0 FOR UPDATE", bookmark.FileId, bookmark.ChannelId, model.BookmarkFileOwner); err != nil {
					return err
				}
				var attached bool
				if err := tx.GetContext(ctx, &attached, "SELECT EXISTS(SELECT FROM channelbookmarks WHERE fileinfoid=$1 AND id<>$2 AND deleteat=0)", fileID, bookmark.Id); err != nil {
					return err
				}
				if attached {
					return store.NewErrInvalidInput("ChannelBookmark", "FileId", nil)
				}
			}
		}
		var e error
		res, e = tx.ExecContext(ctx, query, args...)
		return e
	})
	if err != nil {
		return errors.Wrapf(err, "failed to update channel bookmark with id=%s", bookmark.Id)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return errors.Wrapf(err, "failed to get affected rows after updating bookmark with id=%s", bookmark.Id)
	}
	if rowsAffected == 0 {
		return store.NewErrNotFound("ChannelBookmark", bookmark.Id)
	}
	return nil
}

func (s *SqlChannelBookmarkStore) UpdateSortOrder(bookmarkId, channelId string, newIndex int64) ([]*model.ChannelBookmarkWithFileInfo, error) {
	now := model.GetMillis()
	transaction, err := s.GetMaster().Begin()
	if err != nil {
		return nil, err
	}
	defer finalizeTransactionX(transaction, &err)

	if err := transaction.lockConversationWrites(channelId); err != nil {
		return nil, err
	}
	var unavailable bool
	if err := transaction.Get(&unavailable, "SELECT type='file' AND COALESCE(fileinfoid,'')='' FROM channelbookmarks WHERE id=$1 AND channelid=$2 AND deleteat=0 FOR UPDATE", bookmarkId, channelId); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("ChannelBookmark", bookmarkId)
		}
		return nil, err
	}
	if unavailable {
		return nil, store.NewErrInvalidInput("ChannelBookmark", "FileId", nil)
	}
	bookmarks, err := s.GetBookmarksForChannelSince(channelId, 0)
	if err != nil {
		return nil, err
	}

	if (int(newIndex) > len(bookmarks)-1) || newIndex < 0 {
		return nil, store.NewErrInvalidInput("ChannelBookmark", "SortOrder", newIndex)
	}

	currentIndex := -1
	var current *model.ChannelBookmarkWithFileInfo
	for index, b := range bookmarks {
		if b.Id == bookmarkId {
			currentIndex = index
			current = b
			break
		}
	}

	if currentIndex == -1 {
		return nil, store.NewErrNotFound("ChannelBookmark", bookmarkId)
	}

	bookmarks = utils.RemoveElementFromSliceAtIndex(bookmarks, currentIndex)
	bookmarks = slices.Insert(bookmarks, int(newIndex), current)
	caseStmt := sq.Case()
	query := s.getQueryBuilder().
		Update("ChannelBookmarks")

	ids := []string{}
	for index, b := range bookmarks {
		b.SortOrder = int64(index)
		b.UpdateAt = now
		caseStmt = caseStmt.When(sq.Eq{"Id": b.Id}, strconv.FormatInt(int64(index), 10))
		ids = append(ids, b.Id)
	}
	query = query.Set("SortOrder", caseStmt)
	query = query.Set("UpdateAt", now)
	query = query.Where(sq.Eq{"Id": ids})
	queryStr, args, queryErr := query.ToSql()
	if queryErr != nil {
		return nil, queryErr
	}

	if _, updateSortOrderErr := transaction.Exec(queryStr, args...); updateSortOrderErr != nil {
		return nil, updateSortOrderErr
	}

	err = transaction.Commit()
	return bookmarks, err
}

func (s *SqlChannelBookmarkStore) Delete(bookmarkId string, deleteFile bool) error {
	now := model.GetMillis()
	transaction, err := s.GetMaster().Begin()
	if err != nil {
		return err
	}
	defer finalizeTransactionX(transaction, &err)
	var ids []string
	if err := transaction.Select(&ids, "SELECT channelid FROM channelbookmarks WHERE id=$1", bookmarkId); err != nil {
		return err
	}
	if err := transaction.lockConversationWrites(ids...); err != nil {
		return err
	}
	query, args, err := s.getQueryBuilder().
		Update("ChannelBookmarks").
		Set("DeleteAt", now).
		Set("UpdateAt", now).
		Where(sq.Eq{"Id": bookmarkId}).
		ToSql()
	if err != nil {
		return errors.Wrap(err, "channel_bookmark_delete_tosql")
	}

	_, err = transaction.Exec(query, args...)
	if err != nil {
		return errors.Wrapf(err, "failed to delete channel bookmark with id=%s", bookmarkId)
	}

	if deleteFile {
		fileIdQuery := s.getSubQueryBuilder().
			Select("FileInfoId").
			From("ChannelBookmarks").
			Where(sq.And{
				sq.Eq{"Id": bookmarkId},
			})

		fileQuery, fileArgs, fileErr := s.getQueryBuilder().
			Update("FileInfo").
			Set("DeleteAt", now).
			Set("UpdateAt", now).
			Where(sq.Expr("Id IN (?)", fileIdQuery)).
			ToSql()

		if fileErr != nil {
			return errors.Wrap(err, "channel_bookmark_delete_tosql")
		}

		_, err = transaction.Exec(fileQuery, fileArgs...)
		if err != nil {
			return errors.Wrapf(err, "failed to delete channel bookmark with id=%s", bookmarkId)
		}
	}

	return transaction.Commit()
}

func (s *SqlChannelBookmarkStore) GetBookmarksForChannelSince(channelId string, since int64) ([]*model.ChannelBookmarkWithFileInfo, error) {
	query := s.getQueryBuilder().
		Select(bookmarkWithFileInfoSliceColumns()...).
		From("ChannelBookmarks cb").
		LeftJoin("FileInfo fi ON cb.FileInfoId = fi.Id").
		Where(sq.Eq{"cb.ChannelId": channelId})

	if since > 0 {
		query = query.Where(sq.Or{
			sq.GtOrEq{"cb.UpdateAt": since},
			sq.GtOrEq{"cb.DeleteAt": since},
		})
	} else {
		query = query.Where(sq.Eq{"cb.DeleteAt": 0})
	}

	query = query.
		OrderBy("cb.SortOrder ASC").
		OrderBy("cb.DeleteAt ASC").
		Limit(model.MaxBookmarksPerChannel * 2) // limit to the double of the cap as an edge case
	queryString, args, err := query.ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "channel_bookmark_getforchanneltsince_tosql")
	}

	bookmarkRows := []model.ChannelBookmarkAndFileInfo{}
	bookmarks := []*model.ChannelBookmarkWithFileInfo{}

	if err := s.GetReplica().Select(&bookmarkRows, queryString, args...); err != nil {
		return nil, errors.Wrapf(err, "failed to find bookmarks")
	}

	for _, bookmark := range bookmarkRows {
		bookmarks = append(bookmarks, bookmark.ToChannelBookmarkWithFileInfo())
	}

	return bookmarks, nil
}
