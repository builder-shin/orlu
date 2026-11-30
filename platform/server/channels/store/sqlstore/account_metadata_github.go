// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"regexp"

	"github.com/jmoiron/sqlx"
)

var (
	errUnknownGitHubMetadata = errors.New("unrecognized GitHub account metadata")
	githubStateKey           = regexp.MustCompile(`^githuboauthkey_([a-z0-9]{15})$`)
	githubWizardKey          = regexp.MustCompile(`^_flow-([a-z0-9]{26})-(setup|oauth|webhook|announcement)$`)
	githubUserID             = regexp.MustCompile(`^[a-z0-9]{26}$`)
)

func githubFixedKey(key, logical string) bool {
	digest := sha256.Sum256([]byte(logical))
	return key == logical || key == base64.StdEncoding.EncodeToString(digest[:])
}

// GitHub v3 stores opaque AppState fields beside the two documented
// delegation slots. Preserve the other fields, including their JSON types.
type githubDeletionWizard struct {
	key, owner, kind, from, to string
	document, state            map[string]json.RawMessage
}

// KV values are byte strings, so duplicate object keys have not already
// been rejected or normalized by PostgreSQL JSONB.
func githubObject(raw []byte) (map[string]json.RawMessage, error) {
	if !json.Valid(raw) {
		return nil, errUnknownGitHubMetadata
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	token, err := d.Token()
	if err != nil || token != json.Delim('{') {
		return nil, errUnknownGitHubMetadata
	}
	fields := map[string]json.RawMessage{}
	for d.More() {
		t, err := d.Token()
		key, ok := t.(string)
		if err != nil || !ok {
			return nil, errUnknownGitHubMetadata
		}
		if _, ok := fields[key]; ok {
			return nil, errUnknownGitHubMetadata
		}
		var value json.RawMessage
		if d.Decode(&value) != nil {
			return nil, errUnknownGitHubMetadata
		}
		fields[key] = value
	}
	return fields, nil
}

func githubString(raw json.RawMessage, dest *string) bool {
	return len(raw) > 0 && raw[0] == '"' && json.Unmarshal(raw, dest) == nil
}

func decodeDeletionWizard(key string, parts []string, data []byte) (*githubDeletionWizard, error) {
	w := &githubDeletionWizard{key: key, owner: parts[1], kind: parts[2]}
	var step string
	var err error
	w.document, err = githubObject(data)
	if err != nil || !githubString(w.document["StepName"], &step) {
		return nil, errUnknownGitHubMetadata
	}
	w.state, err = githubObject(w.document["AppState"])
	if err != nil {
		return nil, err
	}
	for name, dst := range map[string]*string{"DelegatedFrom": &w.from, "DelegatedTo": &w.to} {
		if raw, ok := w.state[name]; ok && !githubString(raw, dst) {
			return nil, errUnknownGitHubMetadata
		}
	}
	return w, nil
}

func purgeGitHubMetadata(ctx context.Context, tx *sqlx.Tx, userID, username string) error {
	// The v3 runtime is retired in this deployment. The table lock also
	// covers new keys between validation and the transaction's commit.
	if _, err := tx.ExecContext(ctx, "LOCK TABLE pluginkeyvaluestore IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return err
	}
	return classifyGitHubMetadata(ctx, tx, tx, userID, username)
}

func classifyGitHubMetadata(ctx context.Context, q sqlx.QueryerContext, apply *sqlx.Tx, userID, username string) error {
	var entries []struct {
		PKey   string
		PValue []byte
	}
	if err := sqlx.SelectContext(ctx, q, &entries, "SELECT pkey,pvalue FROM pluginkeyvaluestore WHERE pluginid='github' ORDER BY pkey"); err != nil {
		return err
	}
	var remove []string
	var wizards []*githubDeletionWizard
	var delegator string
	for _, entry := range entries {
		key := entry.PKey
		switch {
		case githubFixedKey(key, "mmi_botid"):
			var bot bool
			if err := sqlx.GetContext(ctx, q, &bot, "SELECT EXISTS(SELECT FROM bots WHERE convert_to(userid,'UTF8')=$1)", entry.PValue); err != nil {
				return err
			}
			if !bot {
				return errUnknownGitHubMetadata
			}
		case githubFixedKey(key, "mm34646_token_reset_done"):
			if string(entry.PValue) != "done" {
				return errUnknownGitHubMetadata
			}
		case githubStateKey.MatchString(key):
			fields, err := githubObject(entry.PValue)
			var uid, nonce string
			if err != nil || !githubString(fields["user_id"], &uid) || !githubString(fields["token"], &nonce) || !githubUserID.MatchString(uid) || key != "githuboauthkey_"+nonce {
				return errUnknownGitHubMetadata
			}
			for name, value := range fields {
				switch name {
				case "user_id", "token":
				case "private_allowed":
					if string(value) != "true" && string(value) != "false" {
						return errUnknownGitHubMetadata
					}
				default:
					return errUnknownGitHubMetadata
				}
			}
			if uid == userID {
				remove = append(remove, key)
			}
		case githubWizardKey.MatchString(key):
			w, err := decodeDeletionWizard(key, githubWizardKey.FindStringSubmatch(key), entry.PValue)
			if err != nil {
				return err
			}
			wizards = append(wizards, w)
			if w.owner == userID && w.kind == "setup" {
				delegator = w.from
			}
		default:
			return errUnknownGitHubMetadata
		}
	}
	for _, w := range wizards {
		if w.owner == userID {
			remove = append(remove, w.key)
			continue
		}
		changed := false
		if w.from == userID {
			delete(w.state, "DelegatedFrom")
			changed = true
		}
		if w.to != "" && w.to == username && w.kind == "setup" {
			if delegator != w.owner {
				return errUnknownGitHubMetadata
			}
			delete(w.state, "DelegatedTo")
			changed = true
		}
		if changed && apply != nil {
			state, err := json.Marshal(w.state)
			if err != nil {
				return errUnknownGitHubMetadata
			}
			w.document["AppState"] = state
			data, err := json.Marshal(w.document)
			if err != nil {
				return errUnknownGitHubMetadata
			}
			if _, err = apply.ExecContext(ctx, "UPDATE pluginkeyvaluestore SET pvalue=$2 WHERE pluginid='github' AND pkey=$1", w.key, data); err != nil {
				return err
			}
		}
	}
	if apply == nil {
		return nil
	}
	for _, key := range remove {
		if _, err := apply.ExecContext(ctx, "DELETE FROM pluginkeyvaluestore WHERE pluginid='github' AND pkey=$1", key); err != nil {
			return err
		}
	}
	return nil
}
