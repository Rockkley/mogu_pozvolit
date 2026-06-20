// Package password centralises bcrypt hashing, verification, and secure
// random-password generation.
// Previously bcrypt calls were split between user_usecase.go and auth/usecase.go,
// including the timing-safe dummy hash used to prevent email enumeration.
// Collecting them here satisfies SRP and DRY.
package password

import (
	"crypto/rand"
	"math/big"

	"golang.org/x/crypto/bcrypt"
)

const cost = bcrypt.DefaultCost

// charset for GenerateRandom — strips visually ambiguous glyphs (0/O, 1/l/I).
const charset = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// dummyHash is compared against on every "user not found" path so that
// the response latency is indistinguishable from a successful lookup.
// An attacker measuring response time cannot infer whether an email is registered.
var dummyHash []byte

func init() {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-constant-timing"), cost)
	if err != nil {
		panic("password: cannot generate dummy hash: " + err.Error())
	}
	dummyHash = h
}

// Hash returns a bcrypt hash of plain.
func Hash(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Verify returns true when plain matches the stored bcrypt hash.
func Verify(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// TimingSafeCheck runs a bcrypt comparison against the internal dummy hash.
// Call this whenever the requested user was not found so that the caller's
// response time stays constant regardless of whether the email exists.
// Always returns; the result is discarded.
func TimingSafeCheck(plain string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(plain))
}

// GenerateRandom returns a cryptographically random password of the given length.
// Characters are drawn from a charset that excludes visually ambiguous glyphs
// so the password is easy to read in an email.
func GenerateRandom(length int) (string, error) {
	b := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))
	for i := range b {
		n, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		b[i] = charset[n.Int64()]
	}
	return string(b), nil
}
