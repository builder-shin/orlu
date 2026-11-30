// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package accountfilewrite

import (
	"database/sql"
	"errors"
	"io"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/request"
)

type Writer struct {
	session *model.UploadSession
	journal store.AccountFileWriteStore
	storage filestore.ManagedMultipartBackend
}

func New(journal store.AccountFileWriteStore, storage filestore.ManagedMultipartBackend) Writer {
	return Writer{journal: journal, storage: storage}
}

// ForUploadSession binds every prefix and derivative reservation to the
// session snapshot whose input is being consumed.
func (w Writer) ForUploadSession(us *model.UploadSession) Writer {
	w.session = us
	return w
}

var ErrTooLarge = errors.New("file exceeds upload limit")

func (w Writer) Write(rctx request.CTX, info *model.FileInfo, input io.Reader, limit, partSize int64) (*model.AccountFileWrite, error) {
	return w.WriteFor(rctx, info, input, limit, partSize, info.CreatorId, model.AccountFileWriteBinding{}, nil)
}

func (w Writer) WriteFor(rctx request.CTX, info *model.FileInfo, input io.Reader, limit, partSize int64, ownerID string, binding model.AccountFileWriteBinding, source *model.FileInfo) (*model.AccountFileWrite, error) {
	partSize, err := fileWritePartSize(limit, partSize)
	if err != nil {
		return nil, err
	}
	var op *model.AccountFileWrite
	if binding.Purpose == model.FilePurposeSession {
		if w.session == nil {
			return nil, store.ErrFileWriteFenced
		}
		op, err = w.journal.ReserveUpload(rctx, w.session, w.storage.ManagedStorageID())
	} else if binding.Purpose == "" {
		op, err = w.journal.Reserve(rctx, ownerID, info.Id, w.storage.ManagedStorageID())
	} else {
		op, err = w.journal.ReserveFor(rctx, ownerID, info.Id, w.storage.ManagedStorageID(), binding, source)
	}
	if err != nil {
		return nil, err
	}
	return w.streamReserved(rctx, op, info, input, limit, partSize)
}

// WriteAlias streams into the immutable candidate reserved by the deletion lease.
func (w Writer) WriteAlias(rctx request.CTX, op *model.AccountFileWrite, info *model.FileInfo, input io.Reader, limit, partSize int64) (*model.AccountFileWrite, error) {
	if op.Purpose != model.FilePurposeAliasRepair || op.StorageID != w.storage.ManagedStorageID() {
		return nil, store.ErrFileWriteFenced
	}
	partSize, err := fileWritePartSize(limit, partSize)
	if err != nil {
		return nil, err
	}
	return w.streamReserved(rctx, op, info, input, limit, partSize)
}

func fileWritePartSize(limit, partSize int64) (int64, error) {
	if limit < 0 {
		return 0, ErrTooLarge
	}
	// S3 accepts at most 10,000 parts, each at most 5 GiB. Grow lazily for small inputs.
	needed := limit / 10000
	if limit%10000 != 0 {
		needed++
	}
	partSize = max(partSize, int64(5<<20), needed)
	if partSize > 5<<30 {
		return 0, ErrTooLarge
	}
	return partSize, nil
}

func (w Writer) streamReserved(rctx request.CTX, op *model.AccountFileWrite, info *model.FileInfo, input io.Reader, limit, partSize int64) (*model.AccountFileWrite, error) {
	mime := info.MimeType
	if mime == "" {
		mime = "application/octet-stream"
	}
	upload, err := w.storage.BeginManaged(rctx.Context(), op.ID, mime)
	if err != nil {
		return nil, err
	}
	if err = w.journal.Bind(rctx, op, upload); err != nil {
		return nil, err
	}
	var parts []model.AccountFilePart
	var size int64
	for {
		// Consume at most one byte beyond the remaining limit to distinguish EOF.
		remaining := limit - size
		readSize := partSize
		if remaining < readSize {
			readSize = remaining + 1
		}
		data, err := io.ReadAll(io.LimitReader(input, readSize))
		if err != nil {
			return nil, err
		}
		if int64(len(data)) > remaining {
			return nil, ErrTooLarge
		}
		if len(data) == 0 && len(parts) > 0 {
			break
		}
		if len(parts) == 10000 {
			return nil, ErrTooLarge
		}
		if err = w.journal.Renew(rctx, op); err != nil {
			return nil, err
		}
		part, err := w.storage.PutManagedPart(rctx.Context(), op.ID, upload, len(parts)+1, data)
		if err != nil {
			return nil, err
		}
		parts = append(parts, part)
		size += part.Size
		if int64(len(data)) < readSize {
			break
		}
	}
	if err = w.journal.Seal(rctx, op, info.ChannelId, parts); err != nil {
		return nil, err
	}
	// Re-read the primary after the commit. Never publish from caller-supplied parts.
	op, err = w.journal.Get(rctx, op.ID)
	if err != nil {
		return nil, err
	}
	if op.State == model.FileWriteSealed {
		if err = w.publish(rctx, op); err != nil {
			return nil, err
		}
	} else if op.State != model.FileWriteStored {
		return nil, store.ErrFileWriteFenced
	}
	op.State = model.FileWriteStored
	return op, nil
}

func (w Writer) publish(rctx request.CTX, op *model.AccountFileWrite) error {
	if op.State != model.FileWriteSealed || op.StorageID != w.storage.ManagedStorageID() {
		return store.ErrFileWriteFenced
	}
	if err := w.storage.CompleteManaged(rctx.Context(), op.ID, op.UploadID, op.Parts); err != nil {
		object, statErr := w.storage.StatManaged(rctx.Context(), op.ID)
		if statErr != nil {
			return errors.Join(err, statErr)
		}
		if object == nil || object.Nonce != op.ID || object.Size != op.Size {
			return err
		}
	}
	err := w.journal.MarkStored(rctx, op)
	if errors.Is(err, store.ErrFileWriteFenced) {
		current, readErr := w.journal.Get(rctx, op.ID)
		if readErr != nil {
			return readErr
		}
		if current.Generation == op.Generation && current.State == model.FileWriteStored {
			return nil
		}
	}
	return err
}

func (w Writer) Recover(rctx request.CTX, op *model.AccountFileWrite) error {
	// Re-read the durable decision. A caller may hold a snapshot from an earlier scan.
	op, err := w.journal.Get(rctx, op.ID)
	if err != nil {
		return err
	}
	if op.StorageID != w.storage.ManagedStorageID() {
		return errors.New("managed storage namespace changed")
	}
	if op.PreviouslyLinked {
		if op.State != model.FileWriteDiscarding {
			return store.ErrFileWriteFenced
		}
		return w.journal.TransferPublishedFile(rctx, op)
	}
	switch op.State {
	case model.FileWriteSealed:
		return w.publish(rctx, op)
	case model.FileWriteReserved, model.FileWriteUploading, model.FileWriteStored:
		if err := w.journal.ClaimCleanup(rctx, op); err != nil {
			return err
		}
		var err error
		op, err = w.journal.Get(rctx, op.ID)
		if err != nil {
			return err
		}
	}
	ctx := rctx.Context()
	switch op.State {
	case model.FileWriteAborting:
		if op.UploadID != "" {
			if err := w.storage.AbortManaged(ctx, op.ID, op.UploadID); err != nil {
				return err
			}
		}
	case model.FileWriteDiscarding:
		obj, err := w.storage.StatManaged(ctx, op.ID)
		if err != nil {
			return err
		}
		if obj != nil && (obj.Nonce != op.ID || obj.Size != op.Size) {
			return errors.New("managed object identity changed")
		}
		if err = w.storage.DeleteManaged(ctx, op.ID); err != nil {
			return err
		}
		obj, err = w.storage.StatManaged(ctx, op.ID)
		if err != nil {
			return err
		}
		if obj != nil {
			return errors.New("managed object remains after delete")
		}
	default:
		return store.ErrFileWriteFenced
	}
	// Fencing makes even a delayed successful Begin on this key unable to bind or upload any bytes.
	// Snapshot before aborting, as some providers invalidate a pagination marker on mutation.
	var unbound []string
	if err := w.storage.WalkManagedUploads(ctx, op.ID, 1000, func(u filestore.ManagedUpload) error { unbound = append(unbound, u.UploadID); return nil }); err != nil {
		return err
	}
	for _, id := range unbound {
		if err := w.storage.AbortManaged(ctx, op.ID, id); err != nil {
			return err
		}
	}
	return w.journal.FinishCleanup(rctx, op)
}

func (w Writer) CleanupAnonymous(rctx request.CTX, u filestore.ManagedUpload) error {
	// Even clock skew cannot evict a reserved writer: skip all its IDs until Bind or a DB fence.
	if u.Initiated.After(time.Now().Add(-time.Hour)) {
		return nil
	}
	op, err := w.journal.Get(rctx, u.Operation)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if op != nil && (op.StorageID != w.storage.ManagedStorageID() || op.State == model.FileWriteReserved || op.UploadID == u.UploadID) {
		return nil
	}
	return w.storage.AbortManaged(rctx.Context(), u.Operation, u.UploadID)
}
