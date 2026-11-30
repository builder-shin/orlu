// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package platform

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/platform/shared/filestore"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

// The deployment operator supplies this evidence after reconciling prior storage,
// external indexes and all writers. The server never issues evidence to itself.
type deletionDeploymentEvidence struct {
	Deployment                string `json:"deployment"`
	StorageID                 string `json:"storage_id"`
	Prefix                    string `json:"prefix"`
	SingleInstance            bool   `json:"single_instance"`
	OldWritersStopped         bool   `json:"old_writers_stopped"`
	LegacyAbsent              bool   `json:"legacy_absent"`
	LegacyGroupTitlesVerified bool   `json:"legacy_group_titles_verified"`
	ExternalIndexAbsent       bool   `json:"external_index_absent"`
}

// Compare these switches individually so two distinct unsupported configurations
// cannot be mistaken for the same boundary while recovering an older deployment.
func UnsupportedAccountDeletionSettings(c *model.Config) []bool {
	return []bool{*c.SqlSettings.DriverName != model.DatabaseDriverPostgres, *c.SqlSettings.DisableDatabaseSearch,
		len(c.SqlSettings.DataSourceReplicas) > 0, len(c.SqlSettings.DataSourceSearchReplicas) > 0,
		*c.ClusterSettings.Enable, !*c.JobSettings.RunJobs, *c.FileSettings.DriverName != model.ImageDriverS3,
		*c.ElasticsearchSettings.EnableIndexing, *c.ElasticsearchSettings.EnableSearching, *c.ElasticsearchSettings.EnableAutocomplete,
		*c.ComplianceSettings.Enable, *c.ConnectedWorkspacesSettings.EnableSharedChannels, *c.ConnectedWorkspacesSettings.EnableRemoteClusterService,
		*c.SqlSettings.Trace, *c.FileSettings.AmazonS3Trace}
}

var deletionProcessStarted = time.Now()

// Operators atomically replace this file after auditing the running deployment.
// Old or inaccessible evidence must also stop recovery of previously accepted jobs.
func currentDeletionEvidence() (deletionDeploymentEvidence, bool) {
	var proof deletionDeploymentEvidence
	path := os.Getenv("ORLU_ACCOUNT_DELETION_PROOF_FILE")
	if !filepath.IsAbs(path) {
		return proof, false
	}
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil || !dir.IsDir() || dir.Mode().Perm() != 0700 {
		return proof, false
	}
	initial, err := os.Lstat(path)
	if err != nil || !initial.Mode().IsRegular() || initial.Mode().Perm() != 0600 || initial.ModTime().Before(deletionProcessStarted) || initial.ModTime().After(time.Now()) {
		return proof, false
	}
	f, err := os.Open(path)
	if err != nil {
		return proof, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !os.SameFile(initial, info) {
		return proof, false
	}
	const maxBytes = 4096
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil || len(data) > maxBytes || json.Unmarshal(data, &proof) != nil {
		return proof, false
	}
	return proof, true
}

func (ps *PlatformService) SetAccountDeletionWorkerRunning(running bool) {
	ps.deletionWorkerRunning.Store(running)
}

func (ps *PlatformService) VerifiedDeletionNamespace() (*model.AccountFileNamespace, error) {
	cfg := ps.Config()
	proof, ok := currentDeletionEvidence()
	if !ok || !ps.deletionWorkerRunning.Load() || !ps.sqlStore.SupportsAccountDeletionSQL(&cfg.SqlSettings) || slices.Contains(UnsupportedAccountDeletionSettings(cfg), true) ||
		proof.Deployment == "" || proof.Deployment != os.Getenv("RAILWAY_DEPLOYMENT_ID") || !proof.SingleInstance || !proof.OldWritersStopped || !proof.LegacyAbsent || !proof.LegacyGroupTitlesVerified || !proof.ExternalIndexAbsent {
		return nil, store.ErrAccountDeletionDenied
	}
	ns := model.AccountFileNamespace{StorageID: proof.StorageID, Prefix: proof.Prefix}
	configured, err := filestore.ConfiguredAccountFileNamespace(&cfg.FileSettings)
	if err != nil || configured == nil || *configured != ns {
		return nil, store.ErrAccountDeletionDenied
	}
	actual, err := filestore.AccountFileNamespaceFor(ps.FileBackend())
	if err != nil || actual == nil || *actual != ns {
		return nil, store.ErrAccountDeletionDenied
	}
	return &ns, nil
}
