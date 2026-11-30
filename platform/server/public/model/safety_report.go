// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import "unicode/utf8"

type SafetyReportInput struct {
	// ReadChannelID binds the submitter’s authorization to the post location checked by the app.
	ReadChannelID string `json:"-"`
	PostID        string `json:"post_id"`
	Reason        string `json:"reason"`
	Comment       string `json:"comment,omitempty"`
}

func (in SafetyReportInput) IsValid() bool {
	if !IsValidId(in.PostID) || utf8.RuneCountInString(in.Comment) > 2000 {
		return false
	}
	switch in.Reason {
	case "harassment", "hate", "sexual_exploitation", "illegal", "rights", "other":
		return true
	}
	return false
}

type SafetyReviewInput struct {
	Action string `json:"action"`
	Result string `json:"result,omitempty"`
}

func (in SafetyReviewInput) IsValid() bool {
	if utf8.RuneCountInString(in.Result) > 500 {
		return false
	}
	switch in.Action {
	case "review", "hide_post", "suspend_user", "close_no_action":
		return true
	}
	return false
}

// SafetyReport contains only the fields returned to a reporter.
type SafetyReport struct {
	ID              string `json:"id"`
	PostID          string `json:"post_id,omitempty"`
	Reason          string `json:"reason"`
	Comment         string `json:"comment,omitempty"`
	Status          string `json:"status"`
	Outcome         string `json:"outcome"`
	Result          string `json:"result,omitempty"`
	CreateAt        int64  `json:"create_at"`
	FirstResponseAt int64  `json:"first_response_at"`
	ClosedAt        int64  `json:"closed_at"`
}

type SafetyReportRecord struct {
	PendingAction string `json:"-"`
	SafetyReport
	ReporterID       string `json:"reporter_id"`
	TargetID         string `json:"target_id,omitempty"`
	ReviewerID       string `json:"reviewer_id,omitempty"`
	ReportedUpdateAt int64  `json:"reported_update_at"`
}

// Source is built on demand from the live post. Its DTO cannot expand a thread or permalink.
type SafetyReportSource struct {
	HasLegacyFiles bool               `json:"-"`
	ChannelID      string             `json:"-"`
	State          string             `json:"state"`
	Message        string             `json:"message,omitempty"`
	UpdateAt       int64              `json:"update_at,omitempty"`
	Files          []SafetyReportFile `json:"files,omitempty"`
}

type SafetyReportFile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SafetyReportDetail struct {
	SafetyReportRecord
	Source SafetyReportSource `json:"source"`
}

// SafetyHideWork is private retry data. Events contain routing IDs and times only.
type SafetyHideWork struct {
	Keys      []string
	Batch     AccountPostPurgeBatch
	Namespace AccountFileNamespace
}
