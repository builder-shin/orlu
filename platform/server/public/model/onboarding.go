// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import (
	"encoding/json"
	"io"
)

// CompleteOnboardingRequest describes parameters of the onboarding completion.
type CompleteOnboardingRequest struct {
	Organization string `json:"organization"` // Organization is the name of the organization
}

func (r *CompleteOnboardingRequest) Auditable() map[string]any {
	return map[string]any{}
}

// CompleteOnboardingRequest decodes a json-encoded request from the given io.Reader.
func CompleteOnboardingRequestFromReader(reader io.Reader) (*CompleteOnboardingRequest, error) {
	var r *CompleteOnboardingRequest
	err := json.NewDecoder(reader).Decode(&r)
	if err != nil {
		return nil, err
	}

	return r, nil
}
