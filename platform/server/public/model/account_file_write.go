// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

// AccountFilePart records the successful response for one immutable part of a private file write.
type AccountFilePart struct {
	Number int    `json:"number"`
	ETag   string `json:"etag"`
	Size   int64  `json:"size"`
}

const (
	FileWriteReserved   = "reserved"
	FileWriteUploading  = "uploading"
	FileWriteSealed     = "sealed"
	FileWriteStored     = "stored"
	FileWriteAborting   = "aborting"
	FileWriteDiscarding = "discarding"
	FileWriteLinked     = "linked"
)

// AccountFileWrite is a private recovery record. It is never an API or Job payload.
type AccountFileWrite struct {
	PreviouslyLinked bool
	RepairPostID     string
	AccountFileWriteBinding
	ID         string
	OwnerID    string
	FileID     string
	StorageID  string
	Key        string
	State      string
	UploadID   string
	Generation int64
	Size       int64
	Parts      []AccountFilePart
}

// AccountFileWriteBinding records the account and resource scope of an unpublished payload.
type AccountFileWriteBinding struct {
	Purpose       string
	ActorID       string
	ChannelID     string
	SourceFileID  string
	SourceOwnerID string
}

const (
	FilePurposeOriginal        = "original"
	FilePurposeImport          = "archive-attachment"
	FilePurposeCopy            = "copy"
	FilePurposeProfile         = "profile"
	FilePurposeImportedProfile = "archive-profile"
	FilePurposeSession         = "session"
	FilePurposeAliasRepair     = "alias-repair"
	FilePurposeReport          = "report"
)

// AccountFileRemove removes one admitted key from the selected physical store.
type AccountFileRemove func(key string, expectedSize *int64) error
type AccountFileExists func(key string) (bool, error)

// AccountFilePurgeItem is a private durable identity retained for association cleanup.
type AccountFilePurgeItem struct {
	ExpectedSize *int64
	ResourceID   string
	Slot         string
	ObjectKey    string
	StorageID    string
}

type AccountFileAlias struct {
	ID            string
	OwnerID       string
	Path          string
	PreviewPath   string
	ThumbnailPath string
	MimeType      string
	UpdateAt      int64
	CreateAt      int64
	DeleteAt      int64
	ChannelID     string
	PostID        string
}

// AccountFileNamespace identifies the raw key interpretation of the active backend.
type AccountFileNamespace struct {
	StorageID string
	Prefix    string
}

// AccountFileRemoval scopes one ordinary primary snapshot and its retry.
type AccountFileRemoval struct {
	AccountFileNamespace
	PostID     string
	UserID     string
	FileID     string
	ImportPath string
}

// AccountFileRetirement carries only the outstanding keys and cache identities.
type AccountFileRetirement struct {
	Keys  []string
	Files []struct{ ID, PostID string }
}

// AccountFileRetirementHook applies the idempotent search and cache effects for a removed row.
type AccountFileRetirementHook func(fileID, postID string) error
