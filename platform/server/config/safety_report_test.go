// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package config

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/builder-shin/orlu/platform/server/public/model"
)

func TestClientBasicSafetyDefault(t *testing.T) {
	cfg := &model.Config{}
	cfg.SetDefaults()
	require.Equal(t, "false", GenerateClientConfig(cfg, "", nil)["EnableBasicSafety"])
	*cfg.ServiceSettings.EnableBasicSafety = true
	require.Equal(t, "true", GenerateClientConfig(cfg, "", nil)["EnableBasicSafety"])
}
