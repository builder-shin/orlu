// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
)

func WithImportDirectory(fn func() string) Option {
	return func(s *SqlStore) error { s.importDirectoryFn = fn; return nil }
}

func (s *SqlStore) importDirectory() string {
	if s.importDirectoryFn != nil {
		return filepath.Clean(s.importDirectoryFn())
	}
	return filepath.Clean(model.ImportSettingsDefaultDirectory)
}

// Managed upload IDs and the configured legacy path are the two actual
// archive resolver bindings. Local-mode paths were provisioned separately.
func (s *SqlStore) lockImportJobSource(tx *sqlxTxWrapper, data model.StringMap) error {
	name := data["import_file"]
	if name == "" || data["local_mode"] == "true" {
		return nil
	}
	if filepath.Base(name) != name {
		return store.ErrFileWriteFenced
	}
	const query = "SELECT f.id, " + filePayloadOwnerSQL + ` AS owner FROM fileinfo f LEFT JOIN posts p ON p.id=f.postid
		WHERE f.deleteat=0 AND ((f.importuploadid=$1 AND f.importuploadid||'_'||f.name=$2) OR f.path=$3)
		ORDER BY f.id LIMIT 2`
	id, _, _ := strings.Cut(name, "_")
	args := []any{id, name, filepath.Join(s.importDirectory(), name)}
	type binding struct{ ID, Owner string }
	var rows []binding
	if err := tx.Select(&rows, query, args...); err != nil {
		return err
	}
	if len(rows) == 0 && !model.IsValidId(id) {
		return nil
	}
	if len(rows) != 1 {
		return store.ErrFileWriteFenced
	}
	before := rows[0]
	if before.Owner != model.UploadNoUserID {
		if err := tx.lockWriteOwners(before.Owner); err != nil {
			return err
		}
	}
	if err := tx.Select(&rows, query+" FOR SHARE OF f", args...); err != nil {
		return err
	}
	if len(rows) != 1 || rows[0] != before {
		return store.ErrFileWriteFenced
	}
	return nil
}

// Consume job references while the acknowledged physical inventory and its
// FileInfo still coexist. A concurrent old worker can update only its extant
// row and a new job must independently acquire the source owner's lock.
func purgeImportJobReferences(ctx context.Context, tx *sqlx.Tx, directory string) error {
	const names = `SELECT f.importuploadid||'_'||f.name FROM fileinfo f JOIN account_purge_fi a USING(id) WHERE f.importuploadid IS NOT NULL
		UNION SELECT substring(f.path FROM length($1::text)+2) FROM fileinfo f JOIN account_purge_fi a USING(id)
		WHERE left(f.path,length($1::text)+1)=$1||'/' AND strpos(substring(f.path FROM length($1::text)+2),'/')=0`
	if _, err := tx.ExecContext(ctx, `DELETE FROM jobs WHERE type='import_process' AND data->>'local_mode' IS DISTINCT FROM 'true' AND data->>'import_file' IN (`+names+`)`, directory); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE jobs SET data=data-'checkpoint_file'-'checkpoint' WHERE type='import_process' AND data->>'local_mode' IS DISTINCT FROM 'true' AND data->>'checkpoint_file' IN (`+names+`)`, directory)
	return err
}
