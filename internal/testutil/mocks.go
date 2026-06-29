package testutil

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
)

// ---- MockUserRepository -----------------------------------------------------

type MockUserRepository struct {
	mu            sync.RWMutex
	users         map[uuid.UUID]entity.User
	emailIndex    map[string]uuid.UUID
	telegramIndex map[int64]uuid.UUID

	CreateErr     error
	GetByEmailErr error
	GetByIDErr    error
	DeleteErr     error
	UpdateErr     error
	ExistsErr     error
	LastSeenErr   error
}

func NewMockUserRepository() *MockUserRepository {
	return &MockUserRepository{
		users:         make(map[uuid.UUID]entity.User),
		emailIndex:    make(map[string]uuid.UUID),
		telegramIndex: make(map[int64]uuid.UUID),
	}
}

func (m *MockUserRepository) CreateUser(_ context.Context, user entity.User) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.emailIndex[user.Email]; exists {
		return apperrors.ErrEmailTaken
	}
	if user.TelegramID != nil {
		if _, exists := m.telegramIndex[*user.TelegramID]; exists {
			return apperrors.ErrTelegramIDTaken
		}
	}
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now().UTC()
	}
	m.users[user.ID] = user
	m.emailIndex[user.Email] = user.ID
	if user.TelegramID != nil {
		m.telegramIndex[*user.TelegramID] = user.ID
	}
	return nil
}

func (m *MockUserRepository) GetUserByEmail(_ context.Context, email string) (entity.User, error) {
	if m.GetByEmailErr != nil {
		return entity.User{}, m.GetByEmailErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	id, ok := m.emailIndex[email]
	if !ok {
		return entity.User{}, apperrors.ErrUserNotFound
	}
	return m.users[id], nil
}

func (m *MockUserRepository) GetUserByID(_ context.Context, id uuid.UUID) (entity.User, error) {
	if m.GetByIDErr != nil {
		return entity.User{}, m.GetByIDErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	if !ok {
		return entity.User{}, apperrors.ErrUserNotFound
	}
	return u, nil
}

func (m *MockUserRepository) GetUserByTelegramID(_ context.Context, telegramID int64) (entity.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	uid, ok := m.telegramIndex[telegramID]
	if !ok {
		return entity.User{}, apperrors.ErrUserNotFound
	}
	return m.users[uid], nil
}

func (m *MockUserRepository) DeleteUser(_ context.Context, id uuid.UUID) error {
	if m.DeleteErr != nil {
		return m.DeleteErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return apperrors.ErrUserNotFound
	}
	delete(m.emailIndex, u.Email)
	if u.TelegramID != nil {
		delete(m.telegramIndex, *u.TelegramID)
	}
	delete(m.users, id)
	return nil
}

func (m *MockUserRepository) UserExists(_ context.Context, id uuid.UUID) (bool, error) {
	if m.ExistsErr != nil {
		return false, m.ExistsErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.users[id]
	return ok, nil
}

func (m *MockUserRepository) UpdateUser(_ context.Context, user entity.User) error {
	if m.UpdateErr != nil {
		return m.UpdateErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.users[user.ID]
	if !ok {
		return apperrors.ErrUserNotFound
	}
	if existingID, taken := m.emailIndex[user.Email]; taken && existingID != user.ID {
		return apperrors.ErrEmailTaken
	}
	// Maintain email index
	if old.Email != user.Email {
		delete(m.emailIndex, old.Email)
		m.emailIndex[user.Email] = user.ID
	}
	// Maintain telegram index
	if old.TelegramID != nil {
		delete(m.telegramIndex, *old.TelegramID)
	}
	if user.TelegramID != nil {
		m.telegramIndex[*user.TelegramID] = user.ID
	}
	m.users[user.ID] = user
	return nil
}

// UpdateLastSeen records the last-login timestamp in the in-memory store.
func (m *MockUserRepository) UpdateLastSeen(_ context.Context, id uuid.UUID, t time.Time) error {
	if m.LastSeenErr != nil {
		return m.LastSeenErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return nil // best-effort — not an error if user vanished
	}
	u.LastSeenAt = t
	m.users[id] = u
	return nil
}

// Helpers for test setup

func (m *MockUserRepository) Seed(user entity.User) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = time.Now().UTC()
	}
	m.users[user.ID] = user
	m.emailIndex[user.Email] = user.ID
	if user.TelegramID != nil {
		m.telegramIndex[*user.TelegramID] = user.ID
	}
}

func (m *MockUserRepository) Get(id uuid.UUID) (entity.User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	return u, ok
}

// ---- MockItemRepository -----------------------------------------------------

type MockItemRepository struct {
	mu    sync.RWMutex
	items map[uuid.UUID]entity.Item

	AddErr    error
	ListErr   error
	DeleteErr error
}

func NewMockItemRepository() *MockItemRepository {
	return &MockItemRepository{items: make(map[uuid.UUID]entity.Item)}
}

func (m *MockItemRepository) AddItem(_ context.Context, item entity.Item) error {
	if m.AddErr != nil {
		return m.AddErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.ID] = item
	return nil
}

func (m *MockItemRepository) ListItemsByUserAndType(_ context.Context, userID uuid.UUID, typ entity.ItemType) ([]entity.Item, error) {
	if m.ListErr != nil {
		return nil, m.ListErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []entity.Item
	for _, it := range m.items {
		if it.UserID == userID && it.Type == typ {
			out = append(out, it)
		}
	}
	if out == nil {
		out = []entity.Item{}
	}
	return out, nil
}

func (m *MockItemRepository) DeleteItem(_ context.Context, userID uuid.UUID, itemID uuid.UUID) error {
	if m.DeleteErr != nil {
		return m.DeleteErr
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	it, ok := m.items[itemID]

	if !ok || it.UserID != userID {
		return apperrors.ErrItemNotFound
	}

	delete(m.items, itemID)

	return nil
}

func (m *MockItemRepository) Seed(item entity.Item) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.items[item.ID] = item
}

// ---- MockSessionRepository --------------------------------------------------

type MockSessionRepository struct {
	mu       sync.RWMutex
	sessions map[string]entity.Session // keyed by token_hash

	CreateErr    error
	GetErr       error
	DeleteErr    error
	DeleteExpErr error
}

func NewMockSessionRepository() *MockSessionRepository {
	return &MockSessionRepository{sessions: make(map[string]entity.Session)}
}

func (m *MockSessionRepository) CreateSession(_ context.Context, s entity.Session) error {
	if m.CreateErr != nil {
		return m.CreateErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.TokenHash] = s
	return nil
}

func (m *MockSessionRepository) GetByTokenHash(_ context.Context, tokenHash string) (entity.Session, error) {
	if m.GetErr != nil {
		return entity.Session{}, m.GetErr
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[tokenHash]
	if !ok {
		return entity.Session{}, apperrors.ErrSessionNotFound
	}
	return s, nil
}

func (m *MockSessionRepository) DeleteSession(_ context.Context, tokenHash string) error {
	if m.DeleteErr != nil {
		return m.DeleteErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, tokenHash)
	return nil
}

func (m *MockSessionRepository) DeleteExpiredSessions(_ context.Context) error {
	if m.DeleteExpErr != nil {
		return m.DeleteExpErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for k, s := range m.sessions {
		if now.After(s.ExpiresAt) {
			delete(m.sessions, k)
		}
	}
	return nil
}

func (m *MockSessionRepository) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions)
}

// ---- MockRateProvider -------------------------------------------------------

type MockRateProvider struct {
	Rates     map[string]float64
	UpdatedAt time.Time
	RatesErr  error
	CurrErr   error
}

func NewMockRateProvider(rates map[string]float64) *MockRateProvider {
	if rates == nil {
		rates = map[string]float64{
			"RUB": 1.0,
			"USD": 0.011,
			"EUR": 0.010,
		}
	}
	return &MockRateProvider{Rates: rates, UpdatedAt: time.Now()}
}

func (m *MockRateProvider) GetRates(_ context.Context, _ string) (map[string]float64, time.Time, error) {
	if m.RatesErr != nil {
		return nil, time.Time{}, m.RatesErr
	}
	return m.Rates, m.UpdatedAt, nil
}

func (m *MockRateProvider) SupportedCurrencies(_ context.Context, _ string) ([]string, error) {
	if m.CurrErr != nil {
		return nil, m.CurrErr
	}
	codes := make([]string, 0, len(m.Rates))
	for k := range m.Rates {
		codes = append(codes, k)
	}
	return codes, nil
}

// ---- MockTokenValidator (for middleware tests) --------------------------------

type MockTokenValidator struct {
	UserID uuid.UUID
	Err    error
}

func (m *MockTokenValidator) ValidateToken(_ context.Context, _ string) (uuid.UUID, error) {
	if m.Err != nil {
		return uuid.Nil, m.Err
	}
	return m.UserID, nil
}

// ---- Error sentinel ----------------------------------------------------------

var ErrInjected = fmt.Errorf("injected test error")
