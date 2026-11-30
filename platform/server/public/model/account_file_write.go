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
)

// AccountFileWrite is a private recovery record. It is never an API or Job payload.
type AccountFileWrite struct {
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
