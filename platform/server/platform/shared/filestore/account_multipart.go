// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package filestore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/builder-shin/orlu/platform/server/public/model"
	s3 "github.com/minio/minio-go/v7"
)

const ManagedFilePrefix = "managed-files/"

var ErrUnverifiedManagedPrefix = errors.New("managed multipart prefix listing is unverified")

const nonceMetadata = "Orlu-Operation"

type ManagedUpload struct {
	Operation, UploadID string
	Initiated           time.Time
}
type ManagedObject struct {
	Nonce string
	Size  int64
}

// ManagedMultipartBackend exposes individual requests without implicit retries on a new upload ID.
type ManagedMultipartBackend interface {
	ManagedStorageID() string
	BeginManaged(context.Context, string, string) (string, error)
	PutManagedPart(context.Context, string, string, int, []byte) (model.AccountFilePart, error)
	CompleteManaged(context.Context, string, string, []model.AccountFilePart) error
	AbortManaged(context.Context, string, string) error
	WalkManagedUploads(context.Context, string, int, func(ManagedUpload) error) error
	StatManaged(context.Context, string) (*ManagedObject, error)
	DeleteManaged(context.Context, string) error
}

var _ ManagedMultipartBackend = (*S3FileBackend)(nil)

// ManagedStorageID pins recovery to the namespace that received the original write.
func (b *S3FileBackend) ManagedStorageID() string {
	namespace := fmt.Sprintf("%t\x00%t\x00%s\x00%s\x00%s\x00%s", b.secure, b.isCloud, b.endpoint, b.region, b.bucket, path.Clean(b.pathPrefix))
	return fmt.Sprintf("%x", sha256.Sum256([]byte(namespace)))
}

func (b *S3FileBackend) managedKey(id string) (string, error) {
	if !model.IsValidId(id) {
		return "", errors.New("invalid managed file operation")
	}
	return path.Join(b.pathPrefix, ManagedFilePrefix, id), nil
}

func (b *S3FileBackend) BeginManaged(ctx context.Context, id, mime string) (string, error) {
	key, err := b.managedKey(id)
	if err != nil {
		return "", err
	}
	options := s3PutOptions(b.encrypt, mime, b.uploadPartSize, b.storageClass)
	options.UserMetadata = map[string]string{nonceMetadata: id}
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	upload, err := (s3.Core{Client: b.privateS3Client()}).NewMultipartUpload(ctx, b.bucket, key, options)
	if err == nil && upload == "" {
		return "", errors.New("empty multipart upload ID")
	}
	if err == nil {
		// Some S3-compatible services silently return an empty page for a parent prefix.
		// A freshly initiated upload is a positive control before accepting that listing.
		now := time.Now()
		next := b.nextManagedProbe.Load()
		if now.Unix() >= next && b.nextManagedProbe.CompareAndSwap(next, now.Add(time.Hour).Unix()) {
			found := errors.New("observed managed upload")
			probeErr := b.walkManagedUploads(ctx, "", 1000, func(u ManagedUpload) error {
				if u.Operation == id && u.UploadID == upload {
					return found
				}
				return nil
			})
			b.managedPrefixVerified.Store(errors.Is(probeErr, found))
		}
	}
	return upload, err
}

func (b *S3FileBackend) PutManagedPart(ctx context.Context, id, upload string, number int, data []byte) (model.AccountFilePart, error) {
	key, err := b.managedKey(id)
	if err != nil {
		return model.AccountFilePart{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	part, err := (s3.Core{Client: b.privateS3Client()}).PutObjectPart(ctx, b.bucket, key, upload, number, bytes.NewReader(data), int64(len(data)), s3.PutObjectPartOptions{DisableContentSha256: b.isCloud})
	if err != nil {
		return model.AccountFilePart{}, err
	}
	if part.PartNumber != number || part.ETag == "" || part.Size != int64(len(data)) {
		return model.AccountFilePart{}, errors.New("invalid multipart response")
	}
	return model.AccountFilePart{Number: number, ETag: part.ETag, Size: part.Size}, nil
}

func (b *S3FileBackend) CompleteManaged(ctx context.Context, id, upload string, parts []model.AccountFilePart) error {
	key, err := b.managedKey(id)
	if err != nil {
		return err
	}
	manifest := make([]s3.CompletePart, len(parts))
	for i, part := range parts {
		manifest[i] = s3.CompletePart{PartNumber: part.Number, ETag: part.ETag}
	}
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	info, err := (s3.Core{Client: b.privateS3Client()}).CompleteMultipartUpload(ctx, b.bucket, key, upload, manifest, s3.PutObjectOptions{})
	if err == nil && info.ETag == "" {
		return errors.New("missing multipart completion result")
	}
	return err
}

func (b *S3FileBackend) StatManaged(ctx context.Context, id string) (*ManagedObject, error) {
	key, err := b.managedKey(id)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	info, err := b.privateS3Client().StatObject(ctx, b.bucket, key, s3.StatObjectOptions{})
	if err != nil {
		if s3.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, nil
		}
		return nil, err
	}
	return &ManagedObject{Nonce: info.Metadata.Get("X-Amz-Meta-" + nonceMetadata), Size: info.Size}, nil
}

func (b *S3FileBackend) DeleteManaged(ctx context.Context, id string) error {
	key, err := b.managedKey(id)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()
	return b.privateS3Client().RemoveObject(ctx, b.bucket, key, s3.RemoveObjectOptions{})
}

// WalkManagedUploads lists exact-key uploads, or all private operations when id is empty.
// Pass both opaque markers through on each page, including when uploads share the same key.
func (b *S3FileBackend) WalkManagedUploads(ctx context.Context, id string, limit int, visit func(ManagedUpload) error) error {
	if id != "" || b.managedPrefixVerified.Load() {
		return b.walkManagedUploads(ctx, id, limit, visit)
	}
	// After a restart the first orphan may predate every live writer. A positive
	// listing still permits narrow cleanup. An unverified empty page proves nothing.
	if err := b.walkManagedUploads(ctx, id, limit, visit); err != nil {
		return err
	}
	return ErrUnverifiedManagedPrefix
}

func (b *S3FileBackend) walkManagedUploads(ctx context.Context, id string, limit int, visit func(ManagedUpload) error) error {
	base := path.Join(b.pathPrefix, ManagedFilePrefix) + "/"
	prefix := base
	if id != "" {
		var err error
		prefix, err = b.managedKey(id)
		if err != nil {
			return err
		}
	}
	var keyMarker, uploadMarker string
	core := s3.Core{Client: b.privateS3Client()}
	for {
		req, cancel := context.WithTimeout(ctx, b.timeout)
		page, err := core.ListMultipartUploads(req, b.bucket, prefix, keyMarker, uploadMarker, "", limit)
		cancel()
		if err != nil {
			return err
		}
		for _, u := range page.Uploads {
			op, ok := strings.CutPrefix(u.Key, base)
			if !ok || !model.IsValidId(op) || (id != "" && op != id) {
				continue
			}
			if u.UploadID == "" || u.Initiated.IsZero() {
				return errors.New("incomplete multipart listing entry")
			}
			if err := visit(ManagedUpload{Operation: op, UploadID: u.UploadID, Initiated: u.Initiated}); err != nil {
				return err
			}
		}
		if !page.IsTruncated {
			return nil
		}
		if page.NextKeyMarker == keyMarker && page.NextUploadIDMarker == uploadMarker {
			return errors.New("multipart listing did not advance")
		}
		keyMarker, uploadMarker = page.NextKeyMarker, page.NextUploadIDMarker
	}
}

func (b *S3FileBackend) AbortManaged(ctx context.Context, id, upload string) error {
	key, err := b.managedKey(id)
	if err != nil {
		return err
	}
	core := s3.Core{Client: b.privateS3Client()}
	req, cancel := context.WithTimeout(ctx, b.timeout)
	err = core.AbortMultipartUpload(req, b.bucket, key, upload)
	cancel()
	if err != nil && s3.ToErrorResponse(err).Code != "NoSuchUpload" {
		return err
	}
	req, cancel = context.WithTimeout(ctx, b.timeout)
	_, err = core.ListObjectParts(req, b.bucket, key, upload, 0, 1)
	cancel()
	if err == nil {
		return errors.New("multipart upload still exists after abort")
	}
	if s3.ToErrorResponse(err).Code != "NoSuchUpload" {
		return err
	}
	return b.WalkManagedUploads(ctx, id, 1000, func(u ManagedUpload) error {
		if u.UploadID == upload {
			return errors.New("multipart upload still listed after abort")
		}
		return nil
	})
}
