// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestSafetyReportHideRecoveredByReporterDeletion(t *testing.T) {
	th, backend := setupManagedUpload(t)
	r := th.Context
	st := th.Server.Store()
	reporter, _, proof := deletionProof(t, th)
	author := th.BasicUser.Id
	info, ae := th.App.UploadFileX(r, th.BasicChannel.Id, "report.txt", strings.NewReader("source bytes"), UploadFileSetUserId(author), UploadFileSetTimestamp(time.Now()), UploadFileSetExtractContent(false))
	require.Nil(t, ae)
	post, _, ae := th.App.CreatePostAsUser(r, &model.Post{ChannelId: th.BasicChannel.Id, UserId: author, Message: "source words", FileIds: model.StringArray{info.Id}}, "", true)
	require.Nil(t, ae)
	report, err := st.Safety().SaveReport(r, reporter.Id, model.SafetyReportInput{PostID: post.Id, ReadChannelID: post.ChannelId, Reason: "rights", Comment: "reporter words"})
	require.NoError(t, err)
	files, err := st.FileInfo().GetForPost(post.Id, true, true, false)
	require.NoError(t, err)
	require.Len(t, files, 1)
	ns := fileFixtureNamespace(t, backend)
	work, err := st.Safety().HideReportPost(r, th.SystemAdminUser.Id, report.ID, "action taken", ns, files)
	require.NoError(t, err)
	require.NotEmpty(t, work.Keys)
	// The request terminated immediately after the commit. Bytes still exist.
	exists, err := backend.FileExists(info.Path)
	require.NoError(t, err)
	require.True(t, exists)
	events, closeWS := connectFakeWebSocket(t, th, author, "", []model.WebsocketEventType{model.WebsocketEventPostEdited})
	defer closeWS()
	hash := strings.Repeat("4", 64)
	job, err := th.App.acceptAccountDeletion(r, proof, hash)
	require.NoError(t, err)
	deletion := st.AccountDeletion()
	progress, err := deletion.Claim(r, job.Lease.JobID, model.NewId(), time.Minute)
	require.NoError(t, err)
	for _, stage := range []func() (bool, error){
		func() (bool, error) { return th.App.purgeAccountFiles(r, progress.Lease, ns) },
		func() (bool, error) { return th.App.purgeAccountPosts(r, progress.Lease, ns) },
		func() (bool, error) { return th.App.purgeAccountMetadata(r, progress.Lease, ns) },
	} {
		done := false
		for i := 0; i < 30 && !done; i++ {
			done, err = stage()
			require.NoError(t, err)
		}
		require.True(t, done)
	}
	current, err := deletion.LookupReceipt(r, hash)
	require.NoError(t, err)
	require.Equal(t, model.AccountDeletionCompleted, current.Status)
	exists, err = backend.FileExists(info.Path)
	require.NoError(t, err)
	require.False(t, exists)
	var count int
	require.NoError(t, th.SQLStore.GetMaster().DB().Get(&count, "SELECT count(*) FROM safetyreports WHERE id=$1 OR reporterid=$2 OR reviewerid=$2 OR targetid=$2", report.ID, reporter.Id))
	require.Zero(t, count)
	select {
	case event := <-events:
		var hidden model.Post
		require.NoError(t, json.Unmarshal([]byte(event.GetData()["post"].(string)), &hidden))
		require.Equal(t, post.Id, hidden.Id)
		require.Equal(t, model.PostTypeAccountDeletedRoot, hidden.Type)
		require.Empty(t, hidden.Message)
	case <-time.After(5 * time.Second):
		t.Fatal("missing recovered post notification")
	}
}
