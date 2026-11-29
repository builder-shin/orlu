// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

//go:build enterprise || sourceavailable

package enterprise

import (
	// Needed to ensure the init() method in the EE gets run
	_ "github.com/builder-shin/orlu/platform/server/enterprise/metrics"
	// Needed to ensure the init() method in the EE gets run
	_ "github.com/builder-shin/orlu/platform/server/enterprise/elasticsearch"
)
