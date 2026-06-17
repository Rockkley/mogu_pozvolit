// Package password centralises bcrypt hashing and verification.
// Previously bcrypt calls were split between user_usecase.go and auth/usecase.go,
// including the timing-safe dummy hash used to prevent email enumeration.
// Collecting them here satisfies SRP and DRY.
package password

import "golang.org/x/crypto/bcrypt"

const cost = bcrypt.DefaultCost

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
