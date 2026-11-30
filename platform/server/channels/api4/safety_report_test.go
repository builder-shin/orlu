// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"

	s3 "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/channels/app"
	"github.com/builder-shin/orlu/platform/server/channels/store/sqlstore"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestSafetyReportPermissionsAndLifecycle(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.LoginBasic(t)
	ctx := t.Context()
	post := th.CreatePostWithClient(t, th.Client, th.BasicChannel)
	const route = "/safety/reports"
	input := map[string]string{"post_id": post.Id, "reason": "harassment", "comment": "test comment"}
	_, err := th.Client.DoAPIPostJSON(ctx, route, input)
	require.Error(t, err)
	th.App.UpdateConfig(func(cfg *model.Config) {
		require.NoError(t, json.Unmarshal([]byte(`{"ServiceSettings":{"EnableBasicSafety":true}}`), cfg))
	})
	otherTeam := th.CreateTeamWithClient(t, th.SystemAdminClient)
	private := th.CreateChannelWithClientAndTeam(t, th.SystemAdminClient, model.ChannelTypePrivate, otherTeam.Id)
	privatePost := th.CreatePostWithClient(t, th.SystemAdminClient, private)
	_, err = th.Client.DoAPIPostJSON(ctx, route, map[string]string{"post_id": privatePost.Id, "reason": "other"})
	require.Error(t, err)
	for _, invalid := range []map[string]string{
		{"post_id": post.Id, "reason": "unknown"},
		{"post_id": post.Id, "reason": "other", "comment": strings.Repeat("신", 2001)},
		{"post_id": post.Id, "reason": "other", "reporter_id": th.BasicUser2.Id},
	} {
		_, err = th.Client.DoAPIPostJSON(ctx, route, invalid)
		require.Error(t, err)
	}
	read := func(resp *http.Response, err error) map[string]any {
		t.Helper()
		require.NoError(t, err)
		defer resp.Body.Close()
		var result map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
		return result
	}
	resp, err := th.Client.DoAPIPostJSON(ctx, route, input)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	report := read(resp, err)
	id := report["id"].(string)
	require.Equal(t, "pending", report["status"])
	require.Zero(t, report["first_response_at"])
	require.NotContains(t, report, "reporter_id")
	require.NotContains(t, report, "source")
	require.Equal(t, id, read(th.Client.DoAPIPostJSON(ctx, route, input))["id"])
	list := func(client *model.Client4, scope string) []map[string]any {
		t.Helper()
		response, err := client.DoAPIGet(ctx, route+"?scope="+scope+"&per_page=100", "")
		require.NoError(t, err)
		defer response.Body.Close()
		var items []map[string]any
		require.NoError(t, json.NewDecoder(response.Body).Decode(&items))
		return items
	}
	mine := list(th.Client, "own")
	require.Len(t, mine, 1)
	require.Equal(t, id, mine[0]["id"])
	require.NotContains(t, mine[0], "target_id")
	th.LoginTeamAdmin(t)
	require.Empty(t, list(th.Client, "own"))
	_, err = th.Client.DoAPIGet(ctx, route+"?scope=review", "")
	require.Error(t, err)
	_, err = th.Client.DoAPIGet(ctx, route+"/"+id, "")
	require.Error(t, err)
	th.LoginSystemAdminWithClient(t, th.Client)
	queue := list(th.Client, "review")
	require.Len(t, queue, 1)
	require.Equal(t, th.BasicUser.Id, queue[0]["reporter_id"])
	_, err = th.Client.DoAPIPutJSON(ctx, route+"/"+id, map[string]string{"action": "review", "result": strings.Repeat("공", 501)})
	require.Error(t, err)
	detail := read(th.Client.DoAPIGet(ctx, route+"/"+id, ""))
	require.Equal(t, th.BasicUser.Id, detail["reporter_id"])
	require.Equal(t, "current", detail["source"].(map[string]any)["state"])
	edited := post.Clone()
	edited.Message = "changed after report"
	_, _, err = th.SystemAdminClient.UpdatePost(ctx, post.Id, edited)
	require.NoError(t, err)
	updated := read(th.Client.DoAPIGet(ctx, route+"/"+id, ""))
	require.Equal(t, "edited", updated["source"].(map[string]any)["state"])
	_, err = th.SystemAdminClient.DeletePost(ctx, post.Id)
	require.NoError(t, err)
	gone := read(th.Client.DoAPIGet(ctx, route+"/"+id, ""))
	require.Equal(t, "deleted", gone["source"].(map[string]any)["state"])
	require.NotContains(t, gone["source"], "message")
	reviewed := read(th.Client.DoAPIPutJSON(ctx, route+"/"+id, map[string]string{"action": "review", "result": "looking into the report"}))
	require.Equal(t, "reviewing", reviewed["status"])
	require.Equal(t, "looking into the report", reviewed["result"])
	require.NotZero(t, reviewed["first_response_at"])
	closed := read(th.Client.DoAPIPutJSON(ctx, route+"/"+id, map[string]string{"action": "close_no_action", "result": "review complete"}))
	require.Equal(t, "closed", closed["status"])
	require.Equal(t, reviewed["first_response_at"], closed["first_response_at"])
	th.LoginBasic(t)
	own := read(th.Client.DoAPIGet(ctx, route+"/"+id, ""))
	require.Equal(t, "no_action", own["outcome"])
	require.Equal(t, "review complete", own["result"])
	require.NotContains(t, own, "reviewer_id")
}

func TestSafetyReportSuspendUser(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(cfg *model.Config) { *cfg.ServiceSettings.EnableBasicSafety = true })
	th.LoginBasic2(t)
	p := th.CreatePostWithClient(t, th.Client, th.BasicChannel)
	th.LoginBasic(t)
	res, err := th.Client.DoAPIPostJSON(t.Context(), "/safety/reports", map[string]string{"post_id": p.Id, "reason": "other"})
	require.NoError(t, err)
	defer res.Body.Close()
	var own model.SafetyReport
	require.NoError(t, json.NewDecoder(res.Body).Decode(&own))
	th.LoginSystemAdmin(t)
	reply, err := th.SystemAdminClient.DoAPIPutJSON(t.Context(), "/safety/reports/"+own.ID, map[string]string{"action": "suspend_user"})
	require.NoError(t, err)
	defer reply.Body.Close()
	var closed model.SafetyReport
	require.NoError(t, json.NewDecoder(reply.Body).Decode(&closed))
	require.Equal(t, "account_suspended", closed.Outcome)
	require.NotZero(t, closed.FirstResponseAt)
	u, appErr := th.App.GetUser(th.Context, p.UserId)
	require.Nil(t, appErr)
	require.Positive(t, u.DeleteAt)
	sessions, appErr := th.App.GetSessions(th.Context, p.UserId)
	require.Nil(t, appErr)
	require.Empty(t, sessions)
}

func TestSafetyReportSelfSuspendLeavesOperatorAndReportActive(t *testing.T) {
	th := Setup(t).InitBasic(t)
	th.App.UpdateConfig(func(c *model.Config) {
		*c.ServiceSettings.EnableBasicSafety = true
		*c.TeamSettings.EnableUserDeactivation = true
	})
	th.LoginSystemAdmin(t)
	ctx := t.Context()
	post := th.CreatePostWithClient(t, th.SystemAdminClient, th.BasicChannel)
	r, err := th.SystemAdminClient.DoAPIPostJSON(ctx, "/safety/reports", map[string]string{"post_id": post.Id, "reason": "other"})
	require.NoError(t, err)
	defer r.Body.Close()
	var report model.SafetyReport
	require.NoError(t, json.NewDecoder(r.Body).Decode(&report))
	route := "/safety/reports/" + report.ID
	_, err = th.SystemAdminClient.DoAPIPutJSON(ctx, route, map[string]string{"action": "suspend_user"})
	var denied *model.AppError
	require.ErrorAs(t, err, &denied)
	require.Equal(t, http.StatusForbidden, denied.StatusCode)
	require.Equal(t, "app.safety.report.self_suspension", denied.Id)
	user, _, err := th.SystemAdminClient.GetMe(ctx, "")
	require.NoError(t, err)
	require.Zero(t, user.DeleteAt)
	row, err := th.Server.Store().Safety().GetReport(th.Context, user.Id, report.ID)
	require.NoError(t, err)
	require.Empty(t, row.PendingAction)
	require.Zero(t, row.ClosedAt)
	closed, err := th.SystemAdminClient.DoAPIPutJSON(ctx, route, map[string]string{"action": "close_no_action"})
	require.NoError(t, err)
	closed.Body.Close()
}

func TestSafetyReportHidePreservesRepliesAndCopies(t *testing.T) {
	endpoint := os.Getenv("ORLU_UGC_TEST_MINIO")
	if endpoint == "" {
		t.Skip("requires isolated MinIO")
	}

	host, _, err := net.SplitHostPort(endpoint)
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1", host)
	settings := filestore.FileBackendSettings{AmazonS3AccessKeyId: os.Getenv("MINIO_ROOT_USER"), AmazonS3SecretAccessKey: os.Getenv("MINIO_ROOT_PASSWORD"), AmazonS3Endpoint: endpoint, AmazonS3Bucket: "safety-" + model.NewId(), AmazonS3PathPrefix: "files", AmazonS3Region: "us-east-1", AmazonS3RequestTimeoutMilliseconds: 5000}
	backend, err := filestore.NewS3FileBackendWithoutBifrost(settings)
	require.NoError(t, err)
	require.NoError(t, backend.MakeBucket())
	raw, err := s3.New(endpoint, &s3.Options{Creds: credentials.NewStaticV4(settings.AmazonS3AccessKeyId, settings.AmazonS3SecretAccessKey, ""), Region: settings.AmazonS3Region})
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx := context.Background()
		for object := range raw.ListObjects(ctx, settings.AmazonS3Bucket, s3.ListObjectsOptions{Recursive: true}) {
			require.NoError(t, object.Err)
			require.NoError(t, raw.RemoveObject(ctx, settings.AmazonS3Bucket, object.Key, s3.RemoveObjectOptions{}))
		}
		require.NoError(t, raw.RemoveBucket(ctx, settings.AmazonS3Bucket))
	})
	var th *TestHelper
	var sql *sqlstore.SqlStore
	if mainHelper.Options.RunParallel {
		st, db, dbSettings, search := mainHelper.GetNewStores(t)
		t.Cleanup(st.Close)
		sql = db
		th = setupTestHelper(t, st, dbSettings, search, false, true, nil, []app.Option{app.SetFileStore(backend)})
	} else {
		st, dbSettings, search := setupStores(t)
		sql = mainHelper.GetSQLStore()
		th = setupTestHelper(t, st, dbSettings, search, false, true, nil, []app.Option{app.SetFileStore(backend)})
	}
	ns, err := filestore.AccountFileNamespaceFor(backend)
	require.NoError(t, err)
	require.NoError(t, sqlstore.WithFileNamespace(func() (*model.AccountFileNamespace, error) { return ns, nil })(sql))
	t.Cleanup(func() { require.NoError(t, sqlstore.WithFileNamespace(nil)(sql)) })
	th.InitLogin(t).InitBasic(t)
	th.App.UpdateConfig(func(cfg *model.Config) {
		*cfg.ServiceSettings.EnableBasicSafety = true
		*cfg.FileSettings.EnablePublicLink = true
	})
	ctx := t.Context()
	th.LoginBasic2(t)
	sourceFile, _, err := th.Client.UploadFile(ctx, []byte("original attachment"), th.BasicChannel.Id, "safetyfilecanary.txt")
	require.NoError(t, err)
	fid := sourceFile.FileInfos[0].Id
	original, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: th.BasicChannel.Id, Message: "originalsafetycanary", FileIds: model.StringArray{fid}})
	require.NoError(t, err)
	original.Message = "revisedsafetycanary"
	original, _, err = th.Client.UpdatePost(ctx, original.Id, original)
	require.NoError(t, err)
	th.LoginBasic(t)
	copied, _, err := th.Client.UploadFile(ctx, []byte("independent attachment"), th.BasicChannel.Id, "independent.txt")
	require.NoError(t, err)
	peerFID := copied.FileInfos[0].Id
	reply, _, err := th.Client.CreatePost(ctx, &model.Post{ChannelId: th.BasicChannel.Id, RootId: original.Id, Message: "independent reply", FileIds: model.StringArray{peerFID}})
	require.NoError(t, err)
	share := th.CreateMessagePostWithClient(t, th.Client, th.BasicChannel, "independent share text")
	_, err = sql.GetMaster().Exec("UPDATE posts SET props=jsonb_set(props,'{previewed_post}',to_jsonb($2::text)) WHERE id=$1", share.Id, original.Id)
	require.NoError(t, err)
	prior, _, err := th.Client.SearchFiles(ctx, th.BasicTeam.Id, "safetyfilecanary", false)
	require.NoError(t, err)
	require.Contains(t, prior.Order, fid)
	public := th.App.GeneratePublicLink(th.Client.URL, sourceFile.FileInfos[0])
	getStatus := func(url string) int {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		require.NoError(t, err)
		res, err := http.DefaultClient.Do(req)
		require.NoError(t, err)
		defer res.Body.Close()
		return res.StatusCode
	}
	require.Equal(t, http.StatusOK, getStatus(public))
	report, err := th.Client.DoAPIPostJSON(ctx, "/safety/reports", map[string]string{"post_id": original.Id, "reason": "rights"})
	require.NoError(t, err)
	defer report.Body.Close()
	var accepted model.SafetyReport
	require.NoError(t, json.NewDecoder(report.Body).Decode(&accepted))
	route := "/safety/reports/" + accepted.ID
	th.LoginSystemAdmin(t)
	exact, err := th.SystemAdminClient.DoAPIGet(ctx, route+"/files/"+fid, "")
	require.NoError(t, err)
	bytes, err := io.ReadAll(exact.Body)
	exact.Body.Close()
	require.NoError(t, err)
	require.Equal(t, "original attachment", string(bytes))
	_, err = th.SystemAdminClient.DoAPIGet(ctx, route+"/files/"+peerFID, "")
	require.Error(t, err)
	_, err = th.Client.DoAPIGet(ctx, route+"/files/"+fid, "")
	require.Error(t, err)
	// Stop at the hide transaction exactly as a request crash would. Ordinary
	// direct and scoped reads must already be fenced before cache publication.
	_, _, err = th.Client.GetFile(ctx, fid)
	require.NoError(t, err)
	_, err = sql.GetMaster().Exec("UPDATE channels SET lastpostat=lastpostat+60000 WHERE id=$1", th.BasicChannel.Id)
	require.NoError(t, err)
	clockPost := th.CreatePostWithClient(t, th.Client, th.BasicChannel)
	_, err = sql.GetMaster().Exec("UPDATE posts SET updateat=updateat+120000 WHERE id=$1", clockPost.Id)
	require.NoError(t, err)
	before, beforeResponse, err := th.Client.GetPostsForChannel(ctx, th.BasicChannel.Id, 0, 30, "", false, false)
	require.NoError(t, err)
	require.Equal(t, "revisedsafetycanary", before.Posts[original.Id].Message)
	_, unchanged, err := th.Client.GetPostsForChannel(ctx, th.BasicChannel.Id, 0, 30, beforeResponse.Etag, false, false)
	require.NoError(t, err)
	require.Equal(t, http.StatusNotModified, unchanged.StatusCode)
	since := int64(0)
	for _, p := range before.Posts {
		since = max(since, p.UpdateAt)
	}
	require.Equal(t, since, before.Posts[clockPost.Id].UpdateAt)
	observed, err := sql.FileInfo().GetForPost(original.Id, true, true, false)
	require.NoError(t, err)
	work, err := sql.Safety().HideReportPost(th.Context, th.SystemAdminUser.Id, accepted.ID, "removed", *ns, observed)
	require.NoError(t, err)
	require.NotEmpty(t, work.Batch.Token)
	unpublished, _, err := th.Client.GetPost(ctx, original.Id, "")
	require.NoError(t, err)
	require.Empty(t, unpublished.Message)
	page, afterResponse, err := th.Client.GetPostsForChannel(ctx, th.BasicChannel.Id, 0, 30, beforeResponse.Etag, false, false)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, afterResponse.StatusCode)
	require.Empty(t, page.Posts[original.Id].Message)
	diff, _, err := th.Client.GetPostsSince(ctx, th.BasicChannel.Id, since, false)
	require.NoError(t, err)
	require.Contains(t, diff.Posts, original.Id)
	require.Empty(t, diff.Posts[original.Id].Message)
	require.Greater(t, diff.Posts[original.Id].UpdateAt, since)
	require.Contains(t, diff.Order, share.Id)
	require.Empty(t, diff.Posts[share.Id].GetPreviewedPostProp())
	for _, suffix := range []string{"", "/info", "/thumbnail", "/preview"} {
		_, err = th.Client.DoAPIGet(ctx, "/files/"+fid+suffix, "")
		require.Error(t, err)
	}
	_, err = th.SystemAdminClient.DoAPIGet(ctx, route+"/files/"+fid, "")
	require.Error(t, err)
	require.Equal(t, http.StatusNotFound, getStatus(public))
	res, err := th.SystemAdminClient.DoAPIPutJSON(ctx, route, map[string]string{"action": "hide_post", "result": "removed"})
	require.NoError(t, err)
	defer res.Body.Close()
	var closed model.SafetyReport
	require.NoError(t, json.NewDecoder(res.Body).Decode(&closed))
	require.Equal(t, "content_hidden", closed.Outcome)
	require.Positive(t, closed.FirstResponseAt)
	current, _, err := th.Client.GetPost(ctx, original.Id, "")
	require.NoError(t, err)
	require.Equal(t, model.PostTypeAccountDeletedRoot, current.Type)
	require.Empty(t, current.UserId)
	require.Empty(t, current.Message)
	require.Empty(t, current.FileIds)
	for _, suffix := range []string{"", "/info", "/thumbnail", "/preview"} {
		_, err := th.Client.DoAPIGet(ctx, "/files/"+fid+suffix, "")
		require.Error(t, err)
	}
	require.Equal(t, http.StatusNotFound, getStatus(public))
	found, _, err := th.Client.SearchPosts(ctx, th.BasicTeam.Id, "originalsafetycanary", false)
	require.NoError(t, err)
	require.NotContains(t, found.Order, original.Id)
	revised, _, err := th.Client.SearchPosts(ctx, th.BasicTeam.Id, "revisedsafetycanary", false)
	require.NoError(t, err)
	require.NotContains(t, revised.Order, original.Id)
	var edits int
	require.NoError(t, sql.GetMaster().DB().Get(&edits, "SELECT count(*) FROM posts WHERE originalid=$1", original.Id))
	require.Zero(t, edits)
	searchFiles, _, err := th.Client.SearchFiles(ctx, th.BasicTeam.Id, "safetyfilecanary", false)
	require.NoError(t, err)
	require.NotContains(t, searchFiles.Order, fid)
	shared, _, err := th.Client.GetPost(ctx, share.Id, "")
	require.NoError(t, err)
	require.Equal(t, share.Message, shared.Message)
	require.Empty(t, shared.GetPreviewedPostProp())
	require.Nil(t, shared.GetPreviewPost())
	kept, _, err := th.Client.GetPost(ctx, reply.Id, "")
	require.NoError(t, err)
	require.Equal(t, reply.Message, kept.Message)
	peerBytes, _, err := th.Client.GetFile(ctx, peerFID)
	require.NoError(t, err)
	require.Equal(t, "independent attachment", string(peerBytes))
	u, ae := th.App.GetUser(th.Context, original.UserId)
	require.Nil(t, ae)
	require.Zero(t, u.DeleteAt)
	t.Run("missing legacy object leaves current text and verified attachment readable", func(t *testing.T) {
		folder, name := model.NewId(), "unavailable.txt"
		relation := fmt.Sprintf("/%s/%s/%s/%s", reply.ChannelId, reply.UserId, folder, name)
		path := fmt.Sprintf("teams/%s/channels/%s/users/%s/%s/%s", th.BasicTeam.Id, reply.ChannelId, reply.UserId, folder, name)
		exists, err := backend.FileExists(path)
		require.NoError(t, err)
		require.False(t, exists)
		_, err = sql.GetMaster().Exec("UPDATE posts SET filenames=$2 WHERE id=$1", reply.Id, fmt.Sprintf("[%q]", relation))
		require.NoError(t, err)
		res, err := th.Client.DoAPIPostJSON(ctx, "/safety/reports", map[string]string{"post_id": reply.Id, "reason": "other"})
		require.NoError(t, err)
		var own model.SafetyReport
		require.NoError(t, json.NewDecoder(res.Body).Decode(&own))
		res.Body.Close()
		route := "/safety/reports/" + own.ID
		read := func() model.SafetyReportDetail {
			resp, err := th.SystemAdminClient.DoAPIGet(ctx, route, "")
			require.NoError(t, err)
			defer resp.Body.Close()
			var item model.SafetyReportDetail
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&item))
			return item
		}
		detail := read()
		require.Equal(t, own.ID, detail.ID)
		require.Equal(t, "pending", detail.Status)
		require.Equal(t, "current", detail.Source.State)
		require.Equal(t, reply.Message, detail.Source.Message)
		require.Equal(t, detail.ReportedUpdateAt, detail.Source.UpdateAt)
		require.Equal(t, []model.SafetyReportFile{{ID: peerFID, Name: "independent.txt"}}, detail.Source.Files)
		resp, err := th.SystemAdminClient.DoAPIGet(ctx, route+"/files/"+peerFID, "")
		require.NoError(t, err)
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		require.NoError(t, err)
		require.Equal(t, "independent attachment", string(data))
		_, err = th.SystemAdminClient.DoAPIGet(ctx, route+"/files/"+folder, "")
		require.Error(t, err)
		_, err = th.Client.DoAPIGet(ctx, route+"/files/"+peerFID, "")
		require.Error(t, err)
		_, err = th.SystemAdminClient.DoAPIPutJSON(ctx, route, map[string]string{"action": "hide_post"})
		require.Error(t, err)
		_, err = sql.GetMaster().Exec("UPDATE posts SET message='latest reviewable text',updateat=updateat+1 WHERE id=$1", reply.Id)
		require.NoError(t, err)
		edited := read()
		require.Equal(t, "edited", edited.Source.State)
		require.Equal(t, "latest reviewable text", edited.Source.Message)
		require.Zero(t, edited.ClosedAt)
	})
	t.Run("legacy conversion protects an independent alias and retries final acknowledgement", func(t *testing.T) {
		db := sql.GetMaster().DB()
		legacy, err := th.Server.Store().Post().Save(th.Context, &model.Post{ChannelId: th.BasicChannel.Id, UserId: th.BasicUser2.Id, Message: "legacy source"})
		require.NoError(t, err)
		folder := model.NewId()
		name := "legacy-reviewed.txt"
		key := fmt.Sprintf("teams/%s/channels/%s/users/%s/%s/%s", th.BasicTeam.Id, legacy.ChannelId, legacy.UserId, folder, name)
		relation := "/" + legacy.ChannelId + "/" + legacy.UserId + "/" + folder + "/" + name
		_, err = db.Exec("UPDATE posts SET filenames=$2 WHERE id=$1", legacy.Id, fmt.Sprintf("[%q]", relation))
		require.NoError(t, err)
		response, err := th.Client.DoAPIPostJSON(ctx, "/safety/reports", map[string]string{"post_id": legacy.Id, "reason": "rights"})
		require.NoError(t, err)
		var item model.SafetyReport
		require.NoError(t, json.NewDecoder(response.Body).Decode(&item))
		response.Body.Close()
		itemRoute := "/safety/reports/" + item.ID
		_, err = th.SystemAdminClient.DoAPIPutJSON(ctx, itemRoute, map[string]string{"action": "hide_post"})
		require.Error(t, err)
		var preserved bool
		require.NoError(t, db.Get(&preserved, "SELECT EXISTS(SELECT FROM safetyreports WHERE id=$1 AND closedat=0 AND pendingaction='') AND EXISTS(SELECT FROM posts WHERE id=$2 AND message='legacy source')", item.ID, legacy.Id))
		require.True(t, preserved)
		const content = "retained alias bytes"
		_, err = backend.WriteFile(strings.NewReader(content), key)
		require.NoError(t, err)
		aliasPost := th.CreatePostWithClient(t, th.Client, th.BasicChannel)
		alias, err := th.Server.Store().FileInfo().Save(th.Context, &model.FileInfo{Id: model.NewId(), CreatorId: th.BasicUser.Id, PostId: aliasPost.Id, ChannelId: aliasPost.ChannelId, Name: "independent-name.txt", Path: key, Size: int64(len(content)), MimeType: "text/plain"})
		require.NoError(t, err)
		_, err = db.Exec("UPDATE posts SET fileids=$2 WHERE id=$1", aliasPost.Id, fmt.Sprintf("[%q]", alias.Id))
		require.NoError(t, err)
		response, err = th.SystemAdminClient.DoAPIGet(ctx, itemRoute, "")
		require.NoError(t, err)
		var detail model.SafetyReportDetail
		require.NoError(t, json.NewDecoder(response.Body).Decode(&detail))
		response.Body.Close()
		require.Equal(t, "current", detail.Source.State)
		require.Len(t, detail.Source.Files, 1)
		require.Equal(t, name, detail.Source.Files[0].Name)
		scoped := itemRoute + "/files/"
		download, err := th.SystemAdminClient.DoAPIGet(ctx, scoped+detail.Source.Files[0].ID, "")
		require.NoError(t, err)
		read, err := io.ReadAll(download.Body)
		download.Body.Close()
		require.NoError(t, err)
		require.Equal(t, content, string(read))
		_, err = th.SystemAdminClient.DoAPIGet(ctx, scoped+alias.Id, "")
		require.Error(t, err)
		_, err = th.Client.DoAPIGet(ctx, scoped+detail.Source.Files[0].ID, "")
		require.Error(t, err)
		_, err = db.Exec(`CREATE FUNCTION fail_safety_close_for_test() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'simulated acknowledgement failure'; END $$;
            CREATE TRIGGER fail_safety_close BEFORE UPDATE ON safetyreports FOR EACH ROW WHEN (NEW.status='closed') EXECUTE FUNCTION fail_safety_close_for_test()`)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, err := db.Exec("DROP TRIGGER IF EXISTS fail_safety_close ON safetyreports; DROP FUNCTION IF EXISTS fail_safety_close_for_test()")
			require.NoError(t, err)
		})
		_, err = th.SystemAdminClient.DoAPIPutJSON(ctx, itemRoute, map[string]string{"action": "hide_post"})
		require.Error(t, err)
		require.NoError(t, db.Get(&preserved, "SELECT EXISTS(SELECT FROM safetyreports WHERE id=$1 AND closedat=0 AND pendingaction='hide_post' AND pendinghide IS NOT NULL) AND EXISTS(SELECT FROM posts WHERE id=$2 AND userid='' AND message='') AND NOT EXISTS(SELECT FROM fileinfo WHERE postid=$2)", item.ID, legacy.Id))
		require.True(t, preserved)
		_, err = db.Exec("DROP TRIGGER fail_safety_close ON safetyreports")
		require.NoError(t, err)
		result, err := th.SystemAdminClient.DoAPIPutJSON(ctx, itemRoute, map[string]string{"action": "hide_post"})
		require.NoError(t, err)
		defer result.Body.Close()
		require.NoError(t, json.NewDecoder(result.Body).Decode(&item))
		require.Equal(t, "content_hidden", item.Outcome)
		bytes, _, err := th.Client.GetFile(ctx, alias.Id)
		require.NoError(t, err)
		require.Equal(t, content, string(bytes))
	})

	t.Run("ordinary legacy migration retains only the matching reported version", func(t *testing.T) {
		db := sql.GetMaster().DB()
		th.LoginBasic2(t)
		post := th.CreatePostWithClient(t, th.Client, th.BasicChannel)
		folder, name := model.NewId(), "normal-read.txt"
		key := fmt.Sprintf("teams/%s/channels/%s/users/%s/%s/%s", th.BasicTeam.Id, post.ChannelId, post.UserId, folder, name)
		_, err := backend.WriteFile(strings.NewReader("existing bytes"), key)
		require.NoError(t, err)
		_, err = db.Exec("UPDATE posts SET filenames=$2 WHERE id=$1", post.Id, fmt.Sprintf("[%q]", "/"+post.ChannelId+"/"+post.UserId+"/"+folder+"/"+name))
		require.NoError(t, err)
		accept := func() model.SafetyReport {
			response, err := th.Client.DoAPIPostJSON(ctx, "/safety/reports", map[string]string{"post_id": post.Id, "reason": "other"})
			require.NoError(t, err)
			defer response.Body.Close()
			var item model.SafetyReport
			require.NoError(t, json.NewDecoder(response.Body).Decode(&item))
			return item
		}
		old := accept()
		_, err = db.Exec("UPDATE posts SET message='edited before normalization',updateat=updateat+1 WHERE id=$1", post.Id)
		require.NoError(t, err)
		th.LoginBasic(t)
		current := accept()
		files, _, err := th.Client.GetFileInfosForPost(ctx, post.Id, "")
		require.NoError(t, err)
		require.Len(t, files, 1)
		read := func(id string) model.SafetyReportDetail {
			resp, err := th.SystemAdminClient.DoAPIGet(ctx, "/safety/reports/"+id, "")
			require.NoError(t, err)
			defer resp.Body.Close()
			var v model.SafetyReportDetail
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&v))
			return v
		}
		require.Equal(t, "edited", read(old.ID).Source.State)
		detail := read(current.ID)
		require.Equal(t, "current", detail.Source.State)
		require.Greater(t, detail.Source.UpdateAt, detail.ReportedUpdateAt)
		require.Equal(t, files[0].Id, detail.Source.Files[0].ID)
		_, err = db.Exec("UPDATE posts SET message='edited after normalization',updateat=updateat+1 WHERE id=$1", post.Id)
		require.NoError(t, err)
		require.Equal(t, "edited", read(current.ID).Source.State)
	})

}
