// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

export type Huddle = {
    id: string;
    channel_id: string;
    team_id: string;
    creator_id: string;
    post_id: string;
    create_at: number;
    end_at: number;
};

export type HuddleParticipant = {
    huddle_id: string;
    user_id: string;
    join_at: number;
    leave_at: number;
    last_seen_at: number;
    muted: boolean;

    // track name -> public
    tracks: Record<string, boolean> | null;
};

export type HuddleWithParticipants = {
    huddle: Huddle;
    participants: HuddleParticipant[];
};

export type SessionDescription = {
    type: string;
    sdp: string;
};

export type HuddleICEServer = {
    urls: string[];
    username?: string;
    credential?: string;
};

export type HuddleJoinResponse = {
    huddle: Huddle;
    participants: HuddleParticipant[];
    ice_servers: HuddleICEServer[];
};

export type HuddleLocalTrack = {mid: string; track_name: string};
export type HuddleRemoteTrack = {user_id: string; track_name: string};

export type HuddlePublishRequest = {
    session_description: SessionDescription;
    tracks: HuddleLocalTrack[];
};

export type HuddleSubscribeRequest = {tracks: HuddleRemoteTrack[]};

export type HuddleCloseRequest = {
    mids: string[];
    session_description?: SessionDescription;
};

export type HuddleTrackResult = {
    mid: string;
    track_name: string;
    user_id: string;
    error?: string;
};

export type HuddleSDPResponse = {
    session_description?: SessionDescription;
    tracks: HuddleTrackResult[];
    requires_immediate_renegotiation: boolean;
};
