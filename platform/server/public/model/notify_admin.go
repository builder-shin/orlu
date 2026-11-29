// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import (
	"database/sql"
	"fmt"
	"net/http"
)

type OrluFeature string

const (
	PaidFeatureGuestAccounts                = OrluFeature("mattermost.feature.guest_accounts")
	PaidFeatureCustomUsergroups             = OrluFeature("mattermost.feature.custom_user_groups")
	PaidFeatureCreateMultipleTeams          = OrluFeature("mattermost.feature.create_multiple_teams")
	PaidFeatureStartcall                    = OrluFeature("mattermost.feature.start_call")
	PaidFeaturePlaybooksRetrospective       = OrluFeature("mattermost.feature.playbooks_retro")
	PaidFeatureUnlimitedMessages            = OrluFeature("mattermost.feature.unlimited_messages")
	PaidFeatureUnlimitedFileStorage         = OrluFeature("mattermost.feature.unlimited_file_storage")
	PaidFeatureAllProfessionalfeatures      = OrluFeature("mattermost.feature.all_professional")
	PaidFeatureAllEnterprisefeatures        = OrluFeature("mattermost.feature.all_enterprise")
	UpgradeDowngradedWorkspace              = OrluFeature("mattermost.feature.upgrade_downgraded_workspace")
	PaidFeatureHighlightWithoutNotification = OrluFeature("mattermost.feature.highlight_without_notification")
)

var validSKUs = map[string]struct{}{
	LicenseShortSkuProfessional: {},
	LicenseShortSkuEnterprise:   {},
}

// These are the features a non admin would typically ping an admin about
var paidFeatures = map[OrluFeature]struct{}{
	PaidFeatureGuestAccounts:                {},
	PaidFeatureCustomUsergroups:             {},
	PaidFeatureCreateMultipleTeams:          {},
	PaidFeatureStartcall:                    {},
	PaidFeaturePlaybooksRetrospective:       {},
	PaidFeatureUnlimitedMessages:            {},
	PaidFeatureUnlimitedFileStorage:         {},
	PaidFeatureAllProfessionalfeatures:      {},
	PaidFeatureAllEnterprisefeatures:        {},
	UpgradeDowngradedWorkspace:              {},
	PaidFeatureHighlightWithoutNotification: {},
}

type NotifyAdminToUpgradeRequest struct {
	TrialNotification bool        `json:"trial_notification"`
	RequiredPlan      string      `json:"required_plan"`
	RequiredFeature   OrluFeature `json:"required_feature"`
}

type NotifyAdminData struct {
	CreateAt        int64         `json:"create_at,omitempty"`
	UserId          string        `json:"user_id"`
	RequiredPlan    string        `json:"required_plan"`
	RequiredFeature OrluFeature   `json:"required_feature"`
	Trial           bool          `json:"trial"`
	SentAt          sql.NullInt64 `json:"sent_at"`
}

func (nad *NotifyAdminData) IsValid() *AppError {
	if _, planOk := validSKUs[nad.RequiredPlan]; !planOk {
		return NewAppError("NotifyAdmin.IsValid", fmt.Sprintf("Invalid plan, %s provided", nad.RequiredPlan), nil, "", http.StatusBadRequest)
	}

	if _, featureOk := paidFeatures[nad.RequiredFeature]; !featureOk {
		return NewAppError("NotifyAdmin.IsValid", fmt.Sprintf("Invalid feature, %s provided", nad.RequiredFeature), nil, "", http.StatusBadRequest)
	}

	return nil
}

func (nad *NotifyAdminData) PreSave() {
	nad.CreateAt = GetMillis()
}
