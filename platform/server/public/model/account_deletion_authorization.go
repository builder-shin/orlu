// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package model

import (
	"crypto/sha256"
	"fmt"
	"time"
)

// AccountDeletionAuthorization is an in-process result of interactive
// reauthentication. Its zero value is invalid. Never persist or transmit it.
type AccountDeletionAuthorization struct {
	userID      string
	sessionID   string
	issuedAt    int64
	fingerprint [sha256.Size]byte
	verified    *AccountFileNamespace
}

func (a AccountDeletionAuthorization) UserID() string    { return a.userID }
func (a AccountDeletionAuthorization) SessionID() string { return a.sessionID }
func (AccountDeletionAuthorization) String() string      { return "[account deletion authorization]" }
func (a AccountDeletionAuthorization) GoString() string  { return a.String() }

// IsAccountDeletionSession checks the identity and authentication method. The
// persisted session must additionally be unexpired when issuing and using proof.
func IsAccountDeletionSession(s *Session) bool {
	if s == nil || !IsValidId(s.Id) || !IsValidId(s.UserId) || s.IsUnrestricted() || s.IsOAuth {
		return false
	}
	// Ordinary logins write "false", or omit the flag on older rows.
	for _, key := range []string{UserAuthServiceIsOAuth, UserAuthServiceIsSaml, SessionPropIsBot} {
		if flag := s.Props[key]; flag != "" && flag != "false" {
			return false
		}
	}
	return s.Props[SessionPropType] == "" && s.Props[SessionPropUserAccessTokenId] == "" &&
		s.Props[SessionPropOAuthAppID] == "" && s.Props[SessionPropOrluAppID] == ""
}

func deletionAuthorizedState(u *User, s *Session, now int64, settings *ServiceSettings) bool {
	return u != nil && u.DeleteAt == 0 && !u.IsBot && !u.IsRemote() &&
		u.Password != "" && (u.AuthService == "" || u.AuthService == UserAuthServiceEmail) &&
		(!u.MfaActive || u.MfaSecret != "") && IsAccountDeletionSession(s) &&
		s.UserId == u.Id && s.Token != "" && s.ExpiresAt > now &&
		settings != nil && settings.SessionIdleTimeoutInMinutes != nil && settings.ExtendSessionLengthWithActivity != nil &&
		!s.IsIdleAt(now, settings)
}

func deletionCredentialFingerprint(u *User, s *Session) [sha256.Size]byte {
	// Quoted strings delimit fields even when they contain quotes or escapes.
	h := sha256.New()
	fmt.Fprintf(h, "%q %q %t %q %q %t %d %q %d %d", u.Password, u.AuthService,
		u.AuthData != nil, u.GetAuthData(), u.MfaSecret, u.MfaActive, u.LastPasswordUpdate,
		s.Token, s.CreateAt, s.ExpiresAt)
	fmt.Fprintf(h, " %q %q", u.Roles, s.Roles)
	return [sha256.Size]byte(h.Sum(nil))
}

// NewAccountDeletionAuthorization takes the credential snapshot that actually
// passed password and active MFA verification, plus the primary session row.
func NewAccountDeletionAuthorization(checked *User, session *Session, now int64, settings *ServiceSettings) (AccountDeletionAuthorization, bool) {
	if !deletionAuthorizedState(checked, session, now, settings) {
		return AccountDeletionAuthorization{}, false
	}
	return AccountDeletionAuthorization{userID: checked.Id, sessionID: session.Id, issuedAt: now,
		fingerprint: deletionCredentialFingerprint(checked, session)}, true
}

// Matches must be called with current primary rows, locked in the acceptance
// transaction, the current session policy, and a time evaluated after locking.
func (a AccountDeletionAuthorization) Matches(user *User, session *Session, now int64, settings *ServiceSettings) bool {
	const lifetime = int64(2 * time.Minute / time.Millisecond)
	return a.issuedAt > 0 && now >= a.issuedAt && now-a.issuedAt < lifetime &&
		deletionAuthorizedState(user, session, now, settings) && a.userID == user.Id && a.sessionID == session.Id &&
		a.fingerprint == deletionCredentialFingerprint(user, session)
}

// WithVerifiedNamespace binds public admission to the independently verified storage deployment.
func (a AccountDeletionAuthorization) WithVerifiedNamespace(ns AccountFileNamespace) AccountDeletionAuthorization {
	a.verified = &ns
	return a
}
func (a AccountDeletionAuthorization) VerifiedNamespace() *AccountFileNamespace { return a.verified }
