package sqllite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/entity"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) CreateSession(ctx context.Context, s entity.Session) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		s.TokenHash, s.UserID.String(), s.ExpiresAt.UTC().Unix(),
	)
	if err != nil {
		return fmt.Errorf("insert session: %w", err)
	}
	return nil
}

func (r *SessionRepository) GetByTokenHash(ctx context.Context, tokenHash string) (entity.Session, error) {
	var s entity.Session
	var userIDStr string
	var expiresAtUnix int64

	err := r.db.QueryRowContext(ctx,
		`SELECT token_hash, user_id, expires_at FROM sessions WHERE token_hash = ?`,
		tokenHash,
	).Scan(&s.TokenHash, &userIDStr, &expiresAtUnix)

	if errors.Is(err, sql.ErrNoRows) {
		return entity.Session{}, fmt.Errorf("session not found")
	}
	if err != nil {
		return entity.Session{}, fmt.Errorf("get session: %w", err)
	}

	s.UserID, err = uuid.Parse(userIDStr)
	if err != nil {
		return entity.Session{}, fmt.Errorf("parse session user_id: %w", err)
	}
	s.ExpiresAt = time.Unix(expiresAtUnix, 0).UTC()
	return s, nil
}

// DeleteSession removes a session by its token hash.
// Idempotent: deleting a non-existent session is not an error.
func (r *SessionRepository) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE token_hash = ?`,
		tokenHash,
	)
	if err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// DeleteExpiredSessions removes all sessions past their expiry time.
// Intended to be called from a background goroutine periodically.
func (r *SessionRepository) DeleteExpiredSessions(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE expires_at < ?`,
		time.Now().UTC().Unix(),
	)
	if err != nil {
		return fmt.Errorf("delete expired sessions: %w", err)
	}
	return nil
}
