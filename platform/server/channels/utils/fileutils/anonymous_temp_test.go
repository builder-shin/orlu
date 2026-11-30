// Copyright (c) 2015-present Mattermost, Inc.
// See LICENSE.txt for license information.

package fileutils

import (
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPayloadTempProcessExit(t *testing.T) {
	if os.Getenv("ORLU_TEST_PAYLOAD_CHILD") == "1" {
		file, err := NewPayloadTemp()
		if err != nil {
			os.Exit(2)
		}
		if _, err = file.WriteString("synthetic fixture"); err != nil {
			os.Exit(3)
		}
		if err = file.Sync(); err != nil {
			os.Exit(4)
		}
		os.Exit(0) // bypass all Go cleanup, as on process termination
	}
	dir := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestPayloadTempProcessExit$")
	cmd.Env = append(os.Environ(), "TMPDIR="+dir, "TMP="+dir, "TEMP="+dir, "ORLU_TEST_PAYLOAD_CHILD=1")
	require.NoError(t, cmd.Run())
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Empty(t, entries)
}
