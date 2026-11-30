// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package api4

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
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
	get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["unsupported_environment"]}`)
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
		get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["unsupported_environment"]}`)
	})

	t.Run("last team administrator must hand over to an active member", func(t *testing.T) {
		team := th.CreateTeamWithClient(t, th.Client)
		team.Email = model.NewId() + "@example.org"
		_, err := th.Server.Store().Team().Update(team)
		require.NoError(t, err)
		th.UpdateUserToTeamAdmin(t, th.BasicUser, team)
		get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["last_team_admin"]}`)
		post(th.Client, valid, http.StatusForbidden)
		th.LinkUserToTeam(t, th.BasicUser2, team)
		th.UpdateUserToTeamAdmin(t, th.BasicUser2, team)
		get(th.Client, `{"enabled":true,"can_delete":false,"blockers":["unsupported_environment"]}`)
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

func TestAnonymousDeletionReceipt(t *testing.T) {
	th := Setup(t)
	client := th.CreateClient()
	const route = "/users/deletion/status"
	for _, tc := range []struct {
		receipt string
		code    int
	}{
		{"malformed", http.StatusBadRequest},
		{"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", http.StatusNotFound},
	} {
		resp, err := client.DoAPIPostJSON(t.Context(), route, map[string]string{"receipt": tc.receipt})
		require.Error(t, err)
		require.Equal(t, tc.code, resp.StatusCode)
		require.NotContains(t, err.Error(), tc.receipt)
	}
	var limited bool
	for i := 0; i < 25; i++ {
		resp, _ := client.DoAPIPostJSON(t.Context(), route, map[string]string{"receipt": "malformed"})
		if resp.StatusCode == http.StatusTooManyRequests {
			limited = true
			break
		}
	}
	require.True(t, limited, "receipt lookup has a dedicated anonymous rate limit")
}

func TestAnonymousReceiptWithSessionAndTrustedProxy(t *testing.T) {
	dbStore, settings, search := setupStores(t)
	th := setupTestHelper(t, dbStore, settings, search, false, true, func(c *model.Config) {
		*c.ServiceSettings.SiteURL = "http://localhost/community"
		*c.RateLimitSettings.Enable = true
		*c.RateLimitSettings.VaryByUser = true
		*c.RateLimitSettings.PerSec = 20
		*c.RateLimitSettings.MaxBurst = 20
		c.ServiceSettings.TrustedProxyIPHeader = []string{"X-Forwarded-For"}
	}, nil)
	ctx := t.Context()
	client := model.NewAPIv4Client(th.CreateClient().URL + "/community")
	const receipt = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	const route = "/users/deletion/status"
	user, err := dbStore.User().Save(th.Context, &model.User{Username: model.NewId(), Email: model.NewId() + "@example.org"})
	require.NoError(t, err)
	session, err := dbStore.Session().Save(th.Context, &model.Session{UserId: user.Id, ExpiresAt: model.GetMillis() + 60000})
	require.NoError(t, err)
	secret := session.Token
	id := model.NewId()
	db := th.Server.Store().GetInternalMasterDB()
	_, err = db.ExecContext(ctx, "INSERT INTO jobs(id,type,status,lastactivityat,data) VALUES($1,'account_deletion','pending',$2,jsonb_build_object('receipt_hash',$3::text,'requested_at',$2::bigint::text))", id, model.GetMillis(), deletionReceiptHash(receipt))
	require.NoError(t, err)
	call := func(ip, auth string) (*http.Response, model.AccountDeletionStatusResponse) {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, client.APIURL+route, strings.NewReader(`{"receipt":"`+receipt+`"}`))
		require.NoError(t, err)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", ip)
		switch auth {
		case "cookie":
			req.AddCookie(&http.Cookie{Name: model.SessionCookieToken, Value: secret})
		case "stale-cookie":
			req.AddCookie(&http.Cookie{Name: model.SessionCookieToken, Value: "expired-" + secret})
		case "header":
			req.Header.Set("Authorization", "Bearer "+secret)
		}
		resp, err := client.HTTPClient.Do(req)
		require.NoError(t, err)
		defer resp.Body.Close()
		var projection model.AccountDeletionStatusResponse
		if resp.StatusCode == http.StatusOK {
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&projection))
		}
		require.Empty(t, resp.Header.Values("Set-Cookie"))
		return resp, projection
	}
	for i, tc := range []struct{ db, status string }{{"pending", "pending"}, {"in_progress", "processing"}, {"pending", "retrying"}, {"success", "completed"}} {
		_, err = db.ExecContext(ctx, `UPDATE jobs SET status=$2,data=CASE WHEN $3 THEN data||'{"fixed_error_code":"transient"}'::jsonb ELSE data-'fixed_error_code' END WHERE id=$1`, id, tc.db, tc.status == "retrying")
		require.NoError(t, err)
		for _, auth := range []string{"cookie", "header", "stale-cookie"} {
			resp, projection := call(fmt.Sprintf("192.0.2.%d", i+1), auth)
			require.Equal(t, http.StatusOK, resp.StatusCode)
			require.EqualValues(t, tc.status, projection.Status)
		}
	}
	limited := false
	for range 50 {
		resp, _ := call("198.51.100.5", "cookie")
		if resp.StatusCode == http.StatusTooManyRequests {
			limited = true
		}
	}
	require.True(t, limited)
	resp, _ := call("198.51.100.6", "header")
	require.Equal(t, http.StatusOK, resp.StatusCode, "a second trusted proxy client has its own quota")
	require.False(t, strings.Contains(th.LogBuffer.String(), secret))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, client.APIURL+route, nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+secret)
	req.Header.Set("X-Forwarded-For", "198.51.100.6")
	require.False(t, strings.Contains(th.Server.RateLimiter.GenerateKey(req), secret))
	req.URL.Path = "/community/api/v4/users/me"
	require.True(t, strings.Contains(th.Server.RateLimiter.GenerateKey(req), secret), "other routes retain normal per-user limiting")
}
