// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

//go:build !windows

package fileutils

import (
	"fmt"
	"os"
)

// NewPayloadTemp unlinks the empty file before returning a writable handle.
func NewPayloadTemp() (*os.File, error) {
	f, err := os.CreateTemp("", "orlu-payload-*")
	if err != nil {
		return nil, err
	}
	if err = os.Remove(f.Name()); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// PayloadTempPath lets a decoder reopen the live descriptor without linking the payload.
func PayloadTempPath(f *os.File) string { return fmt.Sprintf("/dev/fd/%d", f.Fd()) }
