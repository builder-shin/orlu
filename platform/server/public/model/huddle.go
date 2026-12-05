// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

const PostTypeHuddle = "system_huddle"

type Huddle struct {
	Id        string `json:"id"`
	ChannelId string `json:"channel_id"`
	TeamId    string `json:"team_id"`
	CreatorId string `json:"creator_id"`
	PostId    string `json:"post_id"`
	CreateAt  int64  `json:"create_at"`
	EndAt     int64  `json:"end_at"`
}

type HuddleParticipant struct {
	HuddleId     string          `json:"huddle_id"`
	UserId       string          `json:"user_id"`
	SfuSessionId string          `json:"-"`
	JoinAt       int64           `json:"join_at"`
	LeaveAt      int64           `json:"leave_at"`
	LastSeenAt   int64           `json:"last_seen_at"`
	Muted        bool            `json:"muted"`
	Tracks       StringInterface `json:"tracks"` // track name -> public (bool)
	SfuMids      StringArray     `json:"-"`      // open Cloudflare track mids (published and pulled), closed on leave
}

type HuddleWithParticipants struct {
	Huddle       *Huddle              `json:"huddle"`
	Participants []*HuddleParticipant `json:"participants"`
}

type SessionDescription struct {
	Type string `json:"type"`
	SDP  string `json:"sdp"`
}

type HuddleICEServer struct {
	URLs       []string `json:"urls"`
	Username   string   `json:"username,omitempty"`
	Credential string   `json:"credential,omitempty"`
}

type HuddleJoinResponse struct {
	Huddle       *Huddle              `json:"huddle"`
	Participants []*HuddleParticipant `json:"participants"`
	IceServers   []HuddleICEServer    `json:"ice_servers"`
}

type HuddleLocalTrack struct {
	Mid       string `json:"mid"`
	TrackName string `json:"track_name"`
}

type HuddleRemoteTrack struct {
	UserId    string `json:"user_id"`
	TrackName string `json:"track_name"`
}

type HuddlePublishRequest struct {
	SessionDescription SessionDescription `json:"session_description"`
	Tracks             []HuddleLocalTrack `json:"tracks"`
}

type HuddleSubscribeRequest struct {
	Tracks []HuddleRemoteTrack `json:"tracks"`
}

type HuddleCloseRequest struct {
	Mids               []string            `json:"mids"`
	SessionDescription *SessionDescription `json:"session_description,omitempty"`
}

type HuddleTrackResult struct {
	Mid       string `json:"mid"`
	TrackName string `json:"track_name"`
	UserId    string `json:"user_id"`
	Error     string `json:"error,omitempty"`
}

type HuddleSDPResponse struct {
	SessionDescription             *SessionDescription `json:"session_description,omitempty"`
	Tracks                         []HuddleTrackResult `json:"tracks"`
	RequiresImmediateRenegotiation bool                `json:"requires_immediate_renegotiation"`
}

type HuddleParticipantPatch struct {
	Muted *bool `json:"muted"`
}
