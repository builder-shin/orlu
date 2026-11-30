// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"

	"github.com/builder-shin/orlu/platform/server/channels/app/internal/accountfilewrite"
	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type purgeFileBackend interface {
	filestore.ManagedMultipartBackend
	filestore.FileBackend
	PurgeAccountFile(context.Context, string, *int64) error
	AccountFilePrefix() (string, error)
	LegacyTeamIDs(context.Context) ([]string, error)
}

type aliasRepairJournal struct {
	store.AccountFileWriteStore
	deletions store.AccountDeletionStore
	lease     model.AccountDeletionLease
	item      model.AccountFilePurgeItem
	alias     model.AccountFileAlias
}

func (j aliasRepairJournal) transition(r request.CTX, op *model.AccountFileWrite, step, upload string, parts []model.AccountFilePart) error {
	_, err := j.deletions.RepairFileWrite(r, j.lease, j.item, j.alias, op.ID, step, upload, parts)
	return err
}
func (j aliasRepairJournal) Bind(r request.CTX, op *model.AccountFileWrite, id string) error {
	return j.transition(r, op, "bind", id, nil)
}
func (j aliasRepairJournal) Renew(r request.CTX, op *model.AccountFileWrite) error {
	return j.transition(r, op, "renew", "", nil)
}
func (j aliasRepairJournal) Seal(r request.CTX, op *model.AccountFileWrite, _ string, parts []model.AccountFilePart) error {
	return j.transition(r, op, "seal", "", parts)
}
func (j aliasRepairJournal) MarkStored(r request.CTX, op *model.AccountFileWrite) error {
	return j.transition(r, op, "stored", "", nil)
}

func (a *App) repairFileAlias(r request.CTX, j aliasRepairJournal, backend purgeFileBackend) error {
	op, err := j.deletions.RepairFileWrite(r, j.lease, j.item, j.alias, "", "reserve", "", nil)
	if err != nil {
		return err
	}
	size, err := backend.FileSize(j.item.ObjectKey)
	if err != nil {
		return err
	}
	reader, err := backend.Reader(j.item.ObjectKey)
	if err != nil {
		return err
	}
	defer reader.Close()
	original := sha256.New()
	op, err = accountfilewrite.New(j, backend).WriteAlias(r, op, &model.FileInfo{MimeType: j.alias.MimeType}, io.TeeReader(reader, original), size, *a.Config().FileSettings.AmazonS3UploadPartSizeBytes)
	if err != nil {
		return err
	}
	if op.Size != size {
		return store.ErrFileWriteFenced
	}
	obj, err := backend.StatManaged(r.Context(), op.ID)
	if err != nil {
		return err
	}
	if obj == nil || obj.Nonce != op.ID || obj.Size != size {
		return store.ErrFileWriteFenced
	}
	dest, err := backend.Reader(op.Key)
	if err != nil {
		return err
	}
	defer dest.Close()
	digest := sha256.New()
	copied, err := io.Copy(digest, dest)
	if err != nil {
		return err
	}
	if copied != size || !bytes.Equal(original.Sum(nil), digest.Sum(nil)) {
		return errors.New("independent file copy did not match")
	}
	if err = j.transition(r, op, "commit", "", nil); err != nil {
		return err
	}
	return nil
}

// The verified storage ID and prefix must come from the namespace and old-writer audit.
// Never derive that evidence from the current backend. Each call performs one
// resumable file operation. Completion only permits
// the later metadata phase to consume its durable file inventory.
func (a *App) purgeAccountFiles(r request.CTX, lease model.AccountDeletionLease, verified model.AccountFileNamespace) (bool, error) {
	if a.deletionRemoteEnabled() {
		return false, store.ErrAccountDeletionConflict
	}
	backend, ok := a.Srv().FileBackend().(purgeFileBackend)
	if !ok {
		return false, store.ErrFileWriteFenced
	}
	d := a.Srv().Store().AccountDeletion()
	prefix, err := backend.AccountFilePrefix()
	if err != nil {
		return false, err
	}
	_, err = d.PrepareFilePurge(r, lease, model.AccountFileNamespace{StorageID: backend.ManagedStorageID(), Prefix: prefix}, verified)
	if err != nil {
		return false, err
	}
	op, err := d.NextFileCleanup(r, lease, backend.ManagedStorageID())
	if err != nil {
		return false, err
	}
	if op != nil {
		if op.State == model.FileWriteLinked && op.Purpose == model.FilePurposeAliasRepair {
			a.Srv().Store().FileInfo().InvalidateFilePaths(op.FileID, op.RepairPostID)
			return false, d.ApplyFileCleanup(r, lease, op, "ack")
		}
		cleanup := filePurgeCleanup{AccountFileWriteStore: a.Srv().Store().AccountFileWrite(), deletions: d, lease: lease}
		return false, accountfilewrite.New(cleanup, backend).Recover(r, op)
	}
	item, err := d.NextFilePurge(r, lease)
	if err != nil {
		return false, err
	}
	if item == nil {
		err = d.FinishFilePurge(r, lease, backend.ManagedStorageID(), func(id, post string) error { return a.Srv().Store().FileInfo().FlushRetiredFile(r, id, post) })
		return err == nil, err
	}
	if item.Slot == "posted-dm" {
		teams, err := backend.LegacyTeamIDs(r.Context())
		if err != nil {
			return false, err
		}
		return false, d.ExpandPostedDMFile(r, lease, *item, teams)
	}
	alias, retained, err := d.FilePurgeAlias(r, lease, *item)
	if err != nil {
		return false, err
	}
	if alias != nil {
		j := aliasRepairJournal{AccountFileWriteStore: a.Srv().Store().AccountFileWrite(), deletions: d, lease: lease, item: *item, alias: *alias}
		return false, a.repairFileAlias(r, j, backend)
	}
	if !retained {
		if err = backend.PurgeAccountFile(r.Context(), item.ObjectKey, item.ExpectedSize); err != nil {
			return false, err
		}
	}
	return false, d.FinishFilePurgeItem(r, lease, *item, retained)
}

type filePurgeCleanup struct {
	store.AccountFileWriteStore
	deletions store.AccountDeletionStore
	lease     model.AccountDeletionLease
}

func (j filePurgeCleanup) ClaimCleanup(r request.CTX, op *model.AccountFileWrite) error {
	return j.deletions.ApplyFileCleanup(r, j.lease, op, "claim")
}
func (j filePurgeCleanup) MarkStored(r request.CTX, op *model.AccountFileWrite) error {
	return j.deletions.ApplyFileCleanup(r, j.lease, op, "stored")
}
func (j filePurgeCleanup) FinishCleanup(r request.CTX, op *model.AccountFileWrite) error {
	return j.deletions.ApplyFileCleanup(r, j.lease, op, "finish")
}
