// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package config

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestHuddleConfigDefaultsAndSanitize(t *testing.T) {
	cfg := &model.Config{}
	cfg.SetDefaults()
	s := &cfg.ServiceSettings

	require.False(t, *s.EnableHuddles)
	require.Equal(t, 50, *s.HuddleMaxParticipants)
	require.Equal(t, "", *s.HuddleCloudflareAppId)
	require.Equal(t, "", *s.HuddleCloudflareAppSecret)
	require.Equal(t, "", *s.HuddleCloudflareTurnKeyId)
	require.Equal(t, "", *s.HuddleCloudflareTurnKeyApiToken)

	*s.HuddleCloudflareAppId = "app-id"
	*s.HuddleCloudflareAppSecret = "app-secret"
	*s.HuddleCloudflareTurnKeyApiToken = "turn-token"
	*s.EnableHuddles = true

	sanitized := cfg.Clone()
	sanitized.Sanitize(nil)
	require.Equal(t, model.FakeSetting, *sanitized.ServiceSettings.HuddleCloudflareAppSecret)
	require.Equal(t, model.FakeSetting, *sanitized.ServiceSettings.HuddleCloudflareTurnKeyApiToken)
	require.Equal(t, "app-id", *sanitized.ServiceSettings.HuddleCloudflareAppId)

	// 관리자 설정 저장 시 FakeSetting이 실제 비밀값으로 복원된다.
	Desanitize(cfg, sanitized)
	require.Equal(t, "app-secret", *sanitized.ServiceSettings.HuddleCloudflareAppSecret)
	require.Equal(t, "turn-token", *sanitized.ServiceSettings.HuddleCloudflareTurnKeyApiToken)
	require.NotSame(t, cfg.ServiceSettings.HuddleCloudflareAppSecret, sanitized.ServiceSettings.HuddleCloudflareAppSecret, "values are copied, not shared")
	require.NotSame(t, cfg.ServiceSettings.HuddleCloudflareTurnKeyApiToken, sanitized.ServiceSettings.HuddleCloudflareTurnKeyApiToken)

	props := GenerateClientConfig(cfg, "", nil)
	require.Equal(t, "true", props["EnableHuddles"])
	for k := range props {
		require.False(t, strings.HasPrefix(k, "HuddleCloudflare"), k)
	}
}
