// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package notify_expiring_access_tokens

import (
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/jobs"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

const schedFreq = 1 * time.Hour

func MakeScheduler(jobServer *jobs.JobServer) *jobs.PeriodicScheduler {
	isEnabled := func(_ *model.Config) bool {
		return true
	}
	return jobs.NewPeriodicScheduler(jobServer, model.JobTypeNotifyExpiringAccessTokens, schedFreq, isEnabled)
}
