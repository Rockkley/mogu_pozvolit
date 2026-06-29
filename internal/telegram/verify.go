// Package telegram implements HMAC-SHA256 verification for the
// Telegram Login Widget (https://core.telegram.org/widgets/login).
package telegram

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

// MaxAuthAge is the maximum time between auth_date and server verification.
// Telegram recommends rejecting data older than 24 hours.
const MaxAuthAge = 24 * time.Hour

// AuthData holds the fields sent by the Telegram Login Widget callback.
// All fields except Hash are used to build the data-check string.
type AuthData struct {
	ID        int64
	FirstName string
	LastName  string
	Username  string
	PhotoURL  string
	AuthDate  int64
	Hash      string
}

// Verify checks the HMAC-SHA256 signature of Telegram Login Widget data.
//
// Algorithm (https://core.telegram.org/widgets/login#checking-authorization):
//  1. Build data_check_string: sorted "key=value" pairs joined by "\n",
//     excluding the "hash" field itself.
//  2. secret_key = SHA-256(bot_token)
//  3. expected   = hex(HMAC-SHA256(data_check_string, secret_key))
//  4. Compare expected to the provided hash using a constant-time comparison.
//
// Returns nil if the data is valid and fresh.
func Verify(d AuthData, botToken string) error {
	// Freshness check
	authTime := time.Unix(d.AuthDate, 0)
	if time.Since(authTime) > MaxAuthAge {
		return fmt.Errorf("telegram: auth data expired (age: %s)", time.Since(authTime).Round(time.Second))
	}

	// Build data_check_string: only non-empty optional fields are included.
	pairs := []string{
		fmt.Sprintf("auth_date=%d", d.AuthDate),
		fmt.Sprintf("first_name=%s", d.FirstName),
		fmt.Sprintf("id=%d", d.ID),
	}
	if d.LastName != "" {
		pairs = append(pairs, "last_name="+d.LastName)
	}
	if d.PhotoURL != "" {
		pairs = append(pairs, "photo_url="+d.PhotoURL)
	}
	if d.Username != "" {
		pairs = append(pairs, "username="+d.Username)
	}
	sort.Strings(pairs)
	dataCheckString := strings.Join(pairs, "\n")

	// secret_key = SHA-256(bot_token)
	h := sha256.New()
	h.Write([]byte(botToken))
	secretKey := h.Sum(nil)

	// expected = HMAC-SHA256(data_check_string, secret_key)
	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(dataCheckString))
	expectedHash := hex.EncodeToString(mac.Sum(nil))

	// Constant-time comparison to prevent timing attacks.
	if !hmac.Equal([]byte(expectedHash), []byte(d.Hash)) {
		return fmt.Errorf("telegram: hash mismatch")
	}

	return nil
}
