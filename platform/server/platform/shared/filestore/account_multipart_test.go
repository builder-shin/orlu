// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package filestore

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	s3 "github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
)

func TestAccountMultipartMinIO(t *testing.T) {
	if os.Getenv("ORLU_TASK1B_MINIO") != "1" {
		t.Skip("requires disposable localhost MinIO")
	}
	ctx := t.Context()
	b, err := NewS3FileBackendWithoutBifrost(FileBackendSettings{AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3Endpoint: "127.0.0.1:55900", AmazonS3Bucket: "account-" + model.NewId(), AmazonS3PathPrefix: "tenant/files", AmazonS3RequestTimeoutMilliseconds: 5000, AmazonS3Region: "us-east-1"})
	require.NoError(t, err)
	require.NoError(t, b.client.MakeBucket(ctx, b.bucket, s3.MakeBucketOptions{}))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		require.NoError(t, b.client.RemoveBucket(ctx, b.bucket))
	})
	for _, pieces := range [][][]byte{{{}}, {[]byte("OK")}, {bytes.Repeat([]byte("X"), 5<<20), []byte("last")}} {
		op := model.NewId()
		id, err := b.BeginManaged(ctx, op, "text/plain")
		require.NoError(t, err)
		var manifest []model.AccountFilePart
		var size int64
		for j, piece := range pieces {
			part, err := b.PutManagedPart(ctx, op, id, j+1, piece)
			require.NoError(t, err)
			require.Equal(t, j+1, part.Number)
			require.EqualValues(t, len(piece), part.Size)
			require.NotEmpty(t, part.ETag)
			size += part.Size
			manifest = append(manifest, part)
		}
		bad := append([]model.AccountFilePart(nil), manifest...)
		bad[0].ETag = "bad"
		require.Error(t, b.CompleteManaged(ctx, op, id, bad))
		require.NoError(t, b.CompleteManaged(ctx, op, id, manifest))
		stat, err := b.StatManaged(ctx, op)
		require.NoError(t, err)
		require.Equal(t, op, stat.Nonce)
		require.Equal(t, size, stat.Size)
		raw, err := b.client.StatObject(ctx, b.bucket, "tenant/files/managed-files/"+op, s3.StatObjectOptions{})
		require.NoError(t, err)
		require.Equal(t, "text/plain", raw.ContentType)
		require.NoError(t, b.DeleteManaged(ctx, op))
		require.Error(t, b.CompleteManaged(ctx, op, id, manifest))
		stat, err = b.StatManaged(ctx, op)
		require.NoError(t, err)
		require.Nil(t, stat)
	}
	op := model.NewId()
	ids := map[string]bool{}
	for i := 0; i < 3; i++ {
		id, err := b.BeginManaged(ctx, op, "text/plain")
		require.NoError(t, err)
		ids[id] = true
	}
	// Exercise paging on a real S3 API with a one-entry page.
	seen := map[string]bool{}
	err = b.WalkManagedUploads(ctx, op, 1, func(u ManagedUpload) error {
		require.Equal(t, op, u.Operation)
		require.False(t, seen[u.UploadID])
		seen[u.UploadID] = true
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, ids, seen)
	global := map[string]bool{}
	err = b.WalkManagedUploads(ctx, "", 1, func(u ManagedUpload) error { global[u.UploadID] = true; return nil })
	require.ErrorIs(t, err, ErrUnverifiedManagedPrefix)
	require.Empty(t, global)
	for id := range ids {
		require.NoError(t, b.AbortManaged(ctx, op, id))
		require.NoError(t, b.AbortManaged(ctx, op, id))
	}
}

func TestManagedMultipartRequestOptions(t *testing.T) {
	op := model.NewId()
	var begins atomic.Int64
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Query().Has("uploads"):
			begins.Add(1)
			assert.Equal(t, "/private/tenant/managed-files/"+op, r.URL.Path)
			assert.Equal(t, "text/plain", r.Header.Get("Content-Type"))
			assert.Equal(t, "AES256", r.Header.Get("X-Amz-Server-Side-Encryption"))
			assert.Equal(t, "STANDARD_IA", r.Header.Get("X-Amz-Storage-Class"))
			assert.Equal(t, op, r.Header.Get("X-Amz-Meta-Orlu-Operation"))
			for name := range r.Header {
				if strings.HasPrefix(strings.ToLower(name), "x-amz-meta-") {
					assert.Equal(t, "x-amz-meta-orlu-operation", strings.ToLower(name))
				}
			}
			fmt.Fprint(w, "<InitiateMultipartUploadResult><UploadId>one</UploadId></InitiateMultipartUploadResult>")
		case r.Method == http.MethodGet && r.URL.Query().Has("uploads"):
			fmt.Fprint(w, "<ListMultipartUploadsResult/>")
		case r.Method == http.MethodPost && r.URL.Query().Get("uploadId") == "one":
			// CompleteMultipartUpload can carry an error inside a 200 response.
			fmt.Fprint(w, "<Error><Code>InvalidPart</Code><Message>bad part</Message></Error>")
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer endpoint.Close()
	backend, err := NewS3FileBackendWithoutBifrost(FileBackendSettings{
		AmazonS3Endpoint: strings.TrimPrefix(endpoint.URL, "http://"), AmazonS3Region: "us-east-1", AmazonS3Bucket: "private",
		AmazonS3AccessKeyId: "fixture", AmazonS3SecretAccessKey: "fixture", AmazonS3PathPrefix: "tenant", AmazonS3StorageClass: "STANDARD_IA", AmazonS3SSE: true, AmazonS3RequestTimeoutMilliseconds: 1000,
	})
	require.NoError(t, err)
	_, err = backend.BeginManaged(t.Context(), "../other", "text/plain")
	require.Error(t, err)
	id, err := backend.BeginManaged(t.Context(), op, "text/plain")
	require.NoError(t, err)
	require.Equal(t, "one", id)
	require.EqualValues(t, 1, begins.Load())
	err = backend.CompleteManaged(t.Context(), op, id, []model.AccountFilePart{{Number: 1, ETag: "etag", Size: 1}})
	require.Error(t, err)
	require.Equal(t, "InvalidPart", s3.ToErrorResponse(err).Code)
}

func TestManagedTraceAndPartialListing(t *testing.T) {
	op := model.NewId()
	other := model.NewId()
	const upload = "private-upload-identifier"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Query().Has("uploads"):
			fmt.Fprintf(w, "<InitiateMultipartUploadResult><UploadId>%s</UploadId></InitiateMultipartUploadResult>", upload)
		case r.Method == "GET" && r.URL.Query().Has("uploads"):
			fmt.Fprintf(w, "<ListMultipartUploadsResult><Upload><Key>managed-files/%s</Key><UploadId>earlier</UploadId><Initiated>2025-01-01T00:00:00Z</Initiated></Upload></ListMultipartUploadsResult>", other)
		case r.Method == "PUT":
			w.Header().Set("ETag", "fixture-etag")
			w.WriteHeader(200)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	log, err := mlog.NewLogger()
	require.NoError(t, err)
	buf := &mlog.Buffer{}
	require.NoError(t, mlog.AddWriterTarget(log, buf, true, mlog.StdAll...))
	mlog.InitGlobalLogger(log)
	t.Cleanup(func() { mlog.InitGlobalLogger(nil); require.NoError(t, log.Shutdown()) })
	b, err := NewS3FileBackendWithoutBifrost(FileBackendSettings{AmazonS3Endpoint: strings.TrimPrefix(srv.URL, "http://"), AmazonS3Bucket: "bucket", AmazonS3Region: "us-east-1", AmazonS3AccessKeyId: "fixture", AmazonS3SecretAccessKey: "fixture", AmazonS3Trace: true, AmazonS3RequestTimeoutMilliseconds: 2000})
	require.NoError(t, err)
	id, err := b.BeginManaged(t.Context(), op, "text/plain")
	require.NoError(t, err)
	_, err = b.PutManagedPart(t.Context(), op, id, 1, []byte("body"))
	require.NoError(t, err)
	_, _ = b.StatManaged(t.Context(), op)
	_, _ = b.FileExists(ManagedFilePrefix + op)
	_, _ = b.FileExists("legacy-trace-control")
	require.NoError(t, log.Flush())
	logs := buf.String()
	t.Run("trace", func(t *testing.T) {
		require.True(t, strings.Contains(logs, "legacy-trace-control"))
		require.False(t, strings.Contains(logs, op), "operation leaked")
		require.False(t, strings.Contains(logs, upload), "upload ID leaked")
	})
	t.Run("partial", func(t *testing.T) {
		var seen []string
		err := b.WalkManagedUploads(t.Context(), "", 100, func(u ManagedUpload) error { seen = append(seen, u.Operation); return nil })
		require.Equal(t, []string{other}, seen)
		require.ErrorIs(t, err, ErrUnverifiedManagedPrefix)
	})
}

func TestFileNamespacePreservesNonemptyRootPrefix(t *testing.T) {
	for _, raw := range []string{".", "a/..", ""} {
		b := &S3FileBackend{pathPrefix: raw}
		prefix, err := b.AccountFilePrefix()
		require.NoError(t, err)
		if raw == "" {
			require.Empty(t, prefix)
		} else {
			require.Equal(t, ".", prefix)
		}
	}
}
