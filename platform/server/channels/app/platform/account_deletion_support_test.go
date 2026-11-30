// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDeletionEvidenceAcrossProcessRestart(t *testing.T) {
	const childFlag = "ORLU_TEST_DELETION_PROCESS_RESTART"
	const proofKey = "ORLU_ACCOUNT_DELETION_PROOF_FILE"
	if os.Getenv(childFlag) == "1" {
		_, ok := currentDeletionEvidence()
		require.False(t, ok, "a persisted proof predating this process requires a new audit")
		// Install the new audit result into the same deployment.
		path := os.Getenv(proofKey)
		require.NoError(t, os.WriteFile(path+".new", []byte("{}"), 0600))
		require.NoError(t, os.Rename(path+".new", path))
		_, ok = currentDeletionEvidence()
		require.True(t, ok)
		return
	}

	dir := t.TempDir()
	require.NoError(t, os.Chmod(dir, 0700))
	path := filepath.Join(dir, "proof")
	t.Setenv(proofKey, path)
	t.Setenv("ORLU_ACCOUNT_DELETION_PROOF", "{}")
	_, ok := currentDeletionEvidence()
	require.False(t, ok)
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0600))
	_, ok = currentDeletionEvidence()
	require.True(t, ok)
	require.NoError(t, os.Chmod(dir, 0755))
	_, ok = currentDeletionEvidence()
	require.False(t, ok)
	require.NoError(t, os.Chmod(dir, 0700))
	require.NoError(t, os.Symlink(path, path+".link"))
	t.Setenv(proofKey, path+".link")
	_, ok = currentDeletionEvidence()
	require.False(t, ok)
	t.Setenv(proofKey, path)
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestDeletionEvidenceAcrossProcessRestart$")
	cmd.Env = append(os.Environ(), childFlag+"=1")
	require.NoError(t, cmd.Run())
}
