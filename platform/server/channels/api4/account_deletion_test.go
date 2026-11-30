// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/dgryski/dgoogauth"
	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestAccountDeletionEligibilityAndReauthentication(t *testing.T) {
	th := Setup(t)
	th.LoginBasic(t)
	const route = "/users/me/deletion"
	const receipt = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	ctx := t.Context()
	get := func(client *model.Client4, expected string) {
		t.Helper()
		resp, err := client.DoAPIGet(ctx, route, "")
		require.NoError(t, err)
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		require.JSONEq(t, expected, string(body))
	}
	post := func(client *model.Client4, body map[string]string, status int) {
		t.Helper()
		resp, err := client.DoAPIPostJSON(ctx, route, body)
		require.Error(t, err)
		require.NotNil(t, resp)
		require.Equal(t, status, resp.StatusCode)
		require.NotContains(t, err.Error(), receipt)
		require.NotContains(t, err.Error(), th.BasicUser.Password)
	}
	valid := map[string]string{"receipt": receipt, "password": th.BasicUser.Password}
	get(th.Client, `{"enabled":false,"can_delete":false,"blockers":[]}`)
	post(th.Client, valid, http.StatusForbidden)
	th.App.UpdateConfig(func(cfg *model.Config) {
		*cfg.ServiceSettings.EnableSelfServiceAccountDeletion = true
	})
	get(th.Client, `{"enabled":true,"can_delete":true,"blockers":[]}`)
	get(th.SystemAdminClient, `{"enabled":true,"can_delete":false,"blockers":["system_admin"]}`)
	post(th.SystemAdminClient, valid, http.StatusForbidden)
	post(th.Client, map[string]string{"receipt": receipt, "password": "invalid password"}, http.StatusUnauthorized)
	post(th.Client, map[string]string{"receipt": receipt[:42] + "B", "password": th.BasicUser.Password}, http.StatusBadRequest)
	post(th.Client, map[string]string{"receipt": receipt, "password": th.BasicUser.Password, "user_id": th.BasicUser2.Id}, http.StatusBadRequest)
	post(th.CreateClient(), valid, http.StatusUnauthorized)
	post(th.Client, valid, http.StatusServiceUnavailable)
	user, _, err := th.Client.GetMe(ctx, "")
	require.NoError(t, err)
	require.Zero(t, user.DeleteAt)
	var jobCount int
	err = th.Server.Store().GetInternalMasterDB().QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE type = $1", "account_deletion").Scan(&jobCount)
	require.NoError(t, err)
	require.Zero(t, jobCount)

	t.Run("outgoing callback ownership requires resolution before acceptance", func(t *testing.T) {
		db := th.Server.Store().GetInternalMasterDB()
		id := model.NewId()
		_, err := db.ExecContext(ctx, "INSERT INTO outgoingwebhooks(id,creatorid,deleteat) VALUES ($1,$2,0)", id, th.BasicUser.Id)
		require.NoError(t, err)
		t.Cleanup(func() {
			_, err := db.ExecContext(ctx, "DELETE FROM outgoingwebhooks WHERE id=$1", id)
			require.NoError(t, err)
		})
		get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["outgoing_webhook"]}`)
		post(th.Client, valid, http.StatusForbidden)
		require.NoError(t, th.Server.Store().Webhook().DeleteOutgoing(id, model.GetMillis()))
		get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["outgoing_webhook"]}`)
	})

	t.Run("last team administrator must hand over to an active member", func(t *testing.T) {
		team := th.CreateTeamWithClient(t, th.Client)
		th.UpdateUserToTeamAdmin(t, th.BasicUser, team)
		get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["last_team_admin"]}`)
		post(th.Client, valid, http.StatusForbidden)
		th.LinkUserToTeam(t, th.BasicUser2, team)
		th.UpdateUserToTeamAdmin(t, th.BasicUser2, team)
		get(th.Client, `{"enabled":true,"can_delete":true,"blockers":[]}`)
	})
	t.Run("personal access tokens cannot request deletion", func(t *testing.T) {
		th.App.UpdateConfig(func(cfg *model.Config) { *cfg.ServiceSettings.EnableUserAccessTokens = true })
		token, err := th.App.CreateUserAccessToken(th.Context, &model.UserAccessToken{UserId: th.BasicUser.Id, Description: "deletion eligibility test"})
		require.Nil(t, err)
		client := th.CreateClient()
		client.SetToken(token.Token)
		get(client, `{"enabled":true,"can_delete":false,"blockers":["unsupported_auth"]}`)
		post(client, valid, http.StatusForbidden)
	})
	t.Run("active MFA requires the current code", func(t *testing.T) {
		th.App.UpdateConfig(func(cfg *model.Config) { *cfg.ServiceSettings.EnableMultifactorAuthentication = true })
		secret, appErr := th.App.GenerateMfaSecret(th.Context, th.BasicUser.Id)
		require.Nil(t, appErr)
		users := th.Server.Store().User()
		require.NoError(t, users.UpdateMfaSecret(th.BasicUser.Id, secret.Secret))
		require.NoError(t, users.UpdateMfaActive(th.BasicUser.Id, true))
		th.App.InvalidateCacheForUser(th.BasicUser.Id)
		post(th.Client, valid, http.StatusBadRequest)
		post(th.Client, map[string]string{"receipt": receipt, "password": th.BasicUser.Password, "mfa_code": "invalid"}, http.StatusBadRequest)
		code := dgoogauth.ComputeCode(secret.Secret, time.Now().Unix()/30)
		post(th.Client, map[string]string{"receipt": receipt, "password": th.BasicUser.Password, "mfa_code": fmt.Sprintf("%06d", code)}, http.StatusServiceUnavailable)
		th.App.UpdateConfig(func(cfg *model.Config) { *cfg.ServiceSettings.EnableMultifactorAuthentication = false })
		get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["unsupported_auth"]}`)
		post(th.Client, valid, http.StatusForbidden)
	})

}
