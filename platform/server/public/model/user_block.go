// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

type UserBlockList struct {
	UserIDs []string `json:"user_ids"`
}
