// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

package mfa

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"net/url"
	"strings"

	"github.com/builder-shin/orlu/platform/server/public/model"
	"github.com/builder-shin/orlu/platform/server/third_party/rsc/qr"
	"github.com/dgryski/dgoogauth"
	"github.com/pkg/errors"
)

// InvalidToken indicates the case where the token validation has failed.
var InvalidToken = errors.New("invalid mfa token")

const (
	// This will result in 160 bits of entropy (base32 encoded), as recommended by rfc4226.
	mfaSecretSize = 20
)

type Store interface {
	UpdateMfaSecret(userId, secret string) error
	ConsumeMFATimestep(userID, expectedSecret string, step int64, activate bool) (bool, error)
}

type MFA struct {
	store Store
}

func New(store Store) *MFA {
	return &MFA{store}
}

// newRandomBase32String returns a base32 encoded string of a random slice
// of bytes of the given size. The resulting entropy will be (8 * size) bits.
func newRandomBase32String(size int) string {
	data := make([]byte, size)
	rand.Read(data)
	return base32.StdEncoding.EncodeToString(data)
}

func getIssuerFromURL(uri string) string {
	issuer := "orlu"
	siteURL := strings.TrimSpace(uri)

	if siteURL != "" {
		siteURL = strings.TrimPrefix(siteURL, "https://")
		siteURL = strings.TrimPrefix(siteURL, "http://")
		issuer = strings.TrimPrefix(siteURL, "www.")
	}

	return url.QueryEscape(issuer)
}

// GenerateSecret generates a new user mfa secret and store it with the StoreSecret function provided
func (m *MFA) GenerateSecret(siteURL, userEmail, userID string) (string, []byte, error) {
	issuer := getIssuerFromURL(siteURL)

	secret := newRandomBase32String(mfaSecretSize)

	authLink := fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s", issuer, userEmail, secret, issuer)

	code, err := qr.Encode(authLink, qr.H)

	if err != nil {
		return "", nil, errors.Wrap(err, "unable to generate qr code")
	}

	img := code.PNG()

	if err := m.store.UpdateMfaSecret(userID, secret); err != nil {
		return "", nil, errors.Wrap(err, "unable to store mfa secret")
	}

	return secret, img, nil
}

// Activate enables MFA and consumes the enrollment code in the same write.
func (m *MFA) Activate(userMfaSecret, userID string, token string) error {
	ok, err := m.consumeToken(userID, userMfaSecret, token, true)
	if err != nil {
		return err
	}
	if !ok {
		return InvalidToken
	}
	return nil
}

// Clearing the secret also disables MFA and clears the replay history atomically.
func (m *MFA) Deactivate(userId string) error {
	if err := m.store.UpdateMfaSecret(userId, ""); err != nil {
		return errors.Wrap(err, "unable to store mfa secret")
	}

	return nil
}

// ValidateToken consumes a valid code for the currently active secret.
func (m *MFA) ValidateToken(user *model.User, token string) (bool, error) {
	return m.consumeToken(user.Id, user.MfaSecret, token, false)
}

func (m *MFA) consumeToken(userID, secret, token string, activate bool) (bool, error) {
	config := dgoogauth.OTPConfig{Secret: secret, WindowSize: 3, DisallowReuse: []int{}}
	ok, err := config.Authenticate(strings.TrimSpace(token))
	if err != nil {
		return false, errors.Wrap(err, "unable to parse the token")
	}
	if !ok {
		return false, nil
	}
	// With an empty replay list Authenticate returns exactly the matched time
	// step. The primary store compares it with the shared, durable replay list.
	return m.store.ConsumeMFATimestep(userID, secret, int64(config.DisallowReuse[0]), activate)
}
