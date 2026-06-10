package tests

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mogu_pozvolit/internal/domain/password"
)

// ─── BOUND-001..003: Password validation ────────────────────────────────────

func TestHash_ProducesValidBcryptHash(t *testing.T) {
	hash, err := password.Hash("password123")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(hash, "$2a$"), "expected bcrypt hash prefix")
	assert.True(t, len(hash) >= 60)
}

func TestVerify_CorrectPassword(t *testing.T) {
	hash, _ := password.Hash("correcthorse")
	assert.True(t, password.Verify(hash, "correcthorse"))
}

func TestVerify_WrongPassword(t *testing.T) {
	hash, _ := password.Hash("correcthorse")
	assert.False(t, password.Verify(hash, "wrongpassword"))
}

func TestVerify_EmptyPassword(t *testing.T) {
	hash, _ := password.Hash("notempty")
	assert.False(t, password.Verify(hash, ""))
}

// SEC-001: TimingSafeCheck must complete without panic and take non-zero time
func TestTimingSafeCheck_DoesNotPanic(t *testing.T) {
	start := time.Now()
	password.TimingSafeCheck("some-password")
	elapsed := time.Since(start)
	// bcrypt should take at least 50ms at cost=10
	assert.Greater(t, elapsed.Milliseconds(), int64(50),
		"TimingSafeCheck should perform bcrypt work (took %s)", elapsed)
}

func TestHash_UniquePerCall(t *testing.T) {
	h1, _ := password.Hash("same")
	h2, _ := password.Hash("same")
	assert.NotEqual(t, h1, h2, "bcrypt hashes should be salted uniquely")
}
