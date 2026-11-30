// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/builder-shin/orlu/platform/server/public/shared/request"
	"github.com/jmoiron/sqlx"

	sq "github.com/builder-shin/orlu/platform/server/third_party/squirrel"
	"github.com/pkg/errors"

	"github.com/builder-shin/orlu/platform/server/channels/store"
	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/public/shared/mlog"
)

type SqlTokenStore struct {
	*SqlStore

	tokenSelectQuery sq.SelectBuilder
}

func newSqlTokenStore(sqlStore *SqlStore) store.TokenStore {
	s := SqlTokenStore{
		SqlStore: sqlStore,
	}

	s.tokenSelectQuery = s.getQueryBuilder().
		Select("Token", "CreateAt", "Type", "Extra").
		From("Tokens")

	return &s
}

// Only fields used by the actual credential consumer establish ownership.
func deletionTokenRecipient(kind, extra string) (id, email string) {
	switch kind {
	case model.TokenTypePasswordRecovery, model.TokenTypeVerifyEmail:
		var recipient struct{ UserId string }
		if json.Unmarshal([]byte(extra), &recipient) == nil {
			id = recipient.UserId
		}
	case model.TokenTypeSSOCodeExchange:
		id = model.MapFromJSON(strings.NewReader(extra))["user_id"]
	case model.TokenTypeGuestMagicLink:
		data := model.MapFromJSON(strings.NewReader(extra))
		id, email = data["user_id"], model.NormalizeEmail(data["email"])
	case model.TokenTypeGuestMagicLinkInvitation:
		email = model.NormalizeEmail(model.MapFromJSON(strings.NewReader(extra))["email"])
	case model.TokenTypeSaml:
		email = model.NormalizeEmail(extra)
	case model.TokenTypeOAuth:
		if fields := strings.Split(extra, ":"); len(fields) == 3 {
			email = model.NormalizeEmail(fields[0])
		}
	}
	return id, email
}

// Invitations can bind two separate accounts. An unknown email is a valid
// first-time invite. A known sender must still exist when the write commits.
func invitationOwners(extra string) (sender, recipient string) {
	data := model.MapFromJSON(strings.NewReader(extra))
	return data["senderId"], model.NormalizeEmail(data["email"])
}

func (s SqlTokenStore) saveInvitation(rctx request.CTX, token *model.Token, knownOwner, query string, args []any) error {
	sender, email := invitationOwners(token.Extra)
	return s.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var ids []string
		if email != "" {
			if err := tx.SelectContext(ctx, &ids, "SELECT id FROM users WHERE email=$1", email); err != nil {
				return err
			}
		}
		if knownOwner != "" && (len(ids) != 1 || ids[0] != knownOwner) {
			return store.NewErrInvalidInput("Token", "recipient", nil)
		}
		if sender != "" {
			ids = append(ids, sender)
		}
		if err := lockWriteOwners(ctx, tx, ids); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	})
}

func (s SqlTokenStore) Save(token *model.Token) error {
	return s.saveToken(nil, token, "")
}

// Email-based login credentials must bind the user the issuer authenticated,
// even if a different account now holds the same address.
func (s SqlTokenStore) SaveForUser(rctx request.CTX, token *model.Token, userID string) error {
	if !model.IsValidId(userID) {
		return store.NewErrInvalidInput("Token", "recipient", nil)
	}
	return s.saveToken(rctx, token, userID)
}

// Only reuse unexpired login links bearing both the issuing account ID and
// its current address. A previously consumed token is never inserted again.
func (s SqlTokenStore) GetOrCreateGuestLoginToken(rctx request.CTX, userID, email string) (*model.Token, error) {
	token := model.NewToken(model.TokenTypeGuestMagicLink, model.MapToJSON(map[string]string{"email": email}))
	return s.saveGuestLoginToken(rctx, token, userID, true)
}

func (s SqlTokenStore) saveGuestLoginToken(rctx request.CTX, token *model.Token, userID string, reuse bool) (*model.Token, error) {
	id, email := deletionTokenRecipient(token.Type, token.Extra)
	if !model.IsValidId(userID) || email == "" || (id != "" && id != userID) {
		return nil, store.NewErrInvalidInput("Token", "recipient", nil)
	}
	bound := *token
	bound.Extra = model.MapToJSON(map[string]string{"email": email, "user_id": userID})
	err := s.withWriteOwners(rctx, []string{userID}, func(ctx context.Context, tx *sqlx.Tx) error {
		var matches bool
		if err := tx.GetContext(ctx, &matches, "SELECT EXISTS(SELECT FROM users WHERE id=$1 AND email=$2)", userID, email); err != nil {
			return err
		}
		if !matches {
			return store.NewErrInvalidInput("Token", "recipient", nil)
		}
		if reuse {
			var existing model.Token
			err := tx.GetContext(ctx, &existing, `SELECT token,createat,type,extra FROM tokens WHERE type=$1 AND extra=$2 AND createat >= $3 ORDER BY createat DESC LIMIT 1 FOR SHARE`, bound.Type, bound.Extra, model.GetMillis()-model.MagicLinkExpiryTime)
			if err == nil {
				bound = existing
				return nil
			}
			if err != sql.ErrNoRows {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO tokens(token,createat,type,extra) VALUES($1,$2,$3,$4)`, bound.Token, bound.CreateAt, bound.Type, bound.Extra)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &bound, nil
}

func (s SqlTokenStore) saveToken(rctx request.CTX, token *model.Token, knownOwner string) error {
	if err := token.IsValid(); err != nil {
		return err
	}
	if token.Type == model.TokenTypeGuestMagicLink {
		if knownOwner == "" {
			knownOwner, _ = deletionTokenRecipient(token.Type, token.Extra)
		}
		bound, err := s.saveGuestLoginToken(rctx, token, knownOwner, false)
		if err == nil {
			token.Extra = bound.Extra
		}
		return err
	}
	query, args, err := s.getQueryBuilder().
		Insert("Tokens").
		Columns("Token", "CreateAt", "Type", "Extra").
		Values(token.Token, token.CreateAt, token.Type, token.Extra).
		ToSql()
	if err != nil {
		return errors.Wrap(err, "token_tosql")
	}
	if token.IsInvitationToken() {
		return s.saveInvitation(rctx, token, knownOwner, query, args)
	}
	id, email := deletionTokenRecipient(token.Type, token.Extra)
	if knownOwner != "" && (id != "" && id != knownOwner || email == "" && id == "") {
		return store.NewErrInvalidInput("Token", "recipient", nil)
	}
	if id != "" {
		_, err = s.execOwnerWrite(rctx, id, query, args...)
		return err
	}
	if email == "" {
		_, err = s.GetMaster().DB().Exec(query, args...)
		return err
	}
	return s.withWriteOwners(rctx, nil, func(ctx context.Context, tx *sqlx.Tx) error {
		var owner string
		err := tx.GetContext(ctx, &owner, "SELECT id FROM users WHERE email=$1 FOR SHARE", email)
		if err != nil {
			return err
		} else if knownOwner != "" && owner != knownOwner {
			return store.NewErrInvalidInput("Token", "recipient", nil)
		} else if err = lockWriteOwners(ctx, tx, []string{owner}); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, query, args...)
		return err
	})
}

func (s SqlTokenStore) Delete(token string) error {
	if _, err := s.GetMaster().Exec("DELETE FROM Tokens WHERE Token = ?", token); err != nil {
		return errors.Wrapf(err, "failed to delete Token with value %s", token)
	}
	return nil
}

func (s SqlTokenStore) GetByToken(tokenString string) (*model.Token, error) {
	var token model.Token

	query, args, err := s.tokenSelectQuery.
		Where(sq.Eq{"Token": tokenString}).
		ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "could not build sql query to get token store")
	}

	if err := s.GetReplica().Get(&token, query, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("Token", fmt.Sprintf("Token=%s", tokenString))
		}
		return nil, errors.Wrapf(err, "failed to get Token with value %s", tokenString)
	}

	return &token, nil
}

func (s SqlTokenStore) ConsumeOnce(tokenType, tokenStr string) (*model.Token, error) {
	var token model.Token

	query := `DELETE FROM Tokens WHERE Type = ? AND Token = ? RETURNING *`

	if err := s.GetMaster().Get(&token, query, tokenType, tokenStr); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("Token", tokenStr)
		}
		return nil, errors.Wrapf(err, "failed to consume token with type %s", tokenType)
	}

	return &token, nil
}

func (s SqlTokenStore) Cleanup(expiryTime int64) {
	if _, err := s.GetMaster().Exec("DELETE FROM Tokens WHERE CreateAt < ? AND Type <> ?", expiryTime, model.TokenTypeCWSAccess); err != nil {
		mlog.Error("Unable to cleanup token store.")
	}
}

func (s SqlTokenStore) GetAllTokensByType(tokenType string) ([]*model.Token, error) {
	tokens := []*model.Token{}
	query, args, err := s.tokenSelectQuery.
		Where(sq.Eq{"Type": tokenType}).
		ToSql()
	if err != nil {
		return nil, errors.Wrap(err, "could not build sql query to get all tokens by type")
	}

	if err := s.GetReplica().Select(&tokens, query, args...); err != nil {
		return nil, errors.Wrapf(err, "failed to get all tokens of Type=%s", tokenType)
	}
	return tokens, nil
}

func (s SqlTokenStore) RemoveAllTokensByType(tokenType string) error {
	if _, err := s.GetMaster().Exec("DELETE FROM Tokens WHERE Type = ?", tokenType); err != nil {
		return errors.Wrapf(err, "failed to remove all Tokens with Type=%s", tokenType)
	}
	return nil
}

func (s SqlTokenStore) GetTokenByTypeAndEmail(tokenType string, email string) (*model.Token, error) {
	// Since we are storing the extra information as a plain string, (JSON)
	// we need to compare with the JSON string representation.
	var token model.Token
	query, args, err := s.tokenSelectQuery.
		Where(sq.Eq{"Type": tokenType, "Extra": model.MapToJSON(map[string]string{"email": email})}).
		ToSql()
	if err != nil {
		return nil, errors.Wrapf(err, "could not build sql query to get token by type and email")
	}
	if err := s.GetReplica().Get(&token, query, args...); err != nil {
		if err == sql.ErrNoRows {
			return nil, store.NewErrNotFound("Token", fmt.Sprintf("Type=%s, Email=%s", tokenType, email))
		}
		return nil, errors.Wrapf(err, "failed to get Token with Type=%s and Email=%s", tokenType, email)
	}
	return &token, nil
}
