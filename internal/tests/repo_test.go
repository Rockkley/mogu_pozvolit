package tests

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/entity"
	"mogu_pozvolit/internal/repository/sqlite"
	"mogu_pozvolit/internal/testutil"
)

// ─── UserRepository ───────────────────────────────────────────────────────────

func TestUserRepo_CreateAndGet(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{
		ID:             uuid.New(),
		Nickname:       "Иван",
		Email:          "ivan@test.ru",
		PasswordHash:   "somehash",
		Salary:         0,
		SalaryCurrency: "RUB",
	}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	got, err := repo.GetUserByEmail(context.Background(), "ivan@test.ru")
	require.NoError(t, err)
	assert.Equal(t, u.ID, got.ID)
	assert.Equal(t, "Иван", got.Nickname)
	assert.Equal(t, "ivan@test.ru", got.Email)
}

// NEG-AUTH-001
func TestUserRepo_CreateDuplicate_ReturnsEmailTaken(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Nickname: "A", Email: "dup@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	u2 := entity.User{ID: uuid.New(), Nickname: "B", Email: "dup@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	err := repo.CreateUser(context.Background(), u2)
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrEmailTaken)
}

func TestUserRepo_GetByEmail_NotFound(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	_, err := repo.GetUserByEmail(context.Background(), "nobody@test.ru")
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
}

func TestUserRepo_GetByID(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Nickname: "A", Email: "a@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	got, err := repo.GetUserByID(context.Background(), u.ID)
	require.NoError(t, err)
	assert.Equal(t, u.ID, got.ID)
}

func TestUserRepo_GetByID_NotFound(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	_, err := repo.GetUserByID(context.Background(), uuid.New())
	assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
}

func TestUserRepo_DeleteUser(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Email: "del@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	require.NoError(t, repo.DeleteUser(context.Background(), u.ID))
	_, err := repo.GetUserByID(context.Background(), u.ID)
	assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
}

func TestUserRepo_DeleteUser_NotFound(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	err := repo.DeleteUser(context.Background(), uuid.New())
	assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
}

func TestUserRepo_UserExists(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Email: "ex@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	ok, err := repo.UserExists(context.Background(), u.ID)
	require.NoError(t, err)
	assert.True(t, ok)

	ok2, err2 := repo.UserExists(context.Background(), uuid.New())
	require.NoError(t, err2)
	assert.False(t, ok2)
}

// SET-001: UpdateUser nickname
func TestUserRepo_UpdateUser_Nickname(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Nickname: "Old", Email: "upd@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	u.Nickname = "New"
	require.NoError(t, repo.UpdateUser(context.Background(), u))

	got, _ := repo.GetUserByID(context.Background(), u.ID)
	assert.Equal(t, "New", got.Nickname)
}

// SET-002: UpdateUser salary fields
func TestUserRepo_UpdateUser_Salary(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Email: "s@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	u.Salary = 150000
	u.SalaryCurrency = "USD"
	require.NoError(t, repo.UpdateUser(context.Background(), u))

	got, _ := repo.GetUserByID(context.Background(), u.ID)
	assert.InDelta(t, 150000.0, got.Salary, 0.01)
	assert.Equal(t, "USD", got.SalaryCurrency)
}

// EXP-004: UpdateUser favorite_expense_id (sql.NullString pattern)
func TestUserRepo_UpdateUser_FavoriteExpenseID(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Email: "fav@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	// We need to insert a real item first due to FK constraint
	itemID := uuid.New()
	_, err := db.ExecContext(context.Background(),
		`INSERT INTO items (id, user_id, title, price, currency, created_at, item_type, expense_kind, category, period_code)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		itemID.String(), u.ID.String(), "Coffee", 200.0, "RUB", time.Now().Unix(), "expense", "one_time", "food", "",
	)
	require.NoError(t, err)

	u.FavoriteExpenseID = &itemID
	require.NoError(t, repo.UpdateUser(context.Background(), u))

	got, _ := repo.GetUserByID(context.Background(), u.ID)
	require.NotNil(t, got.FavoriteExpenseID)
	assert.Equal(t, itemID, *got.FavoriteExpenseID)
}

// API-PATCH-003: Clear FK by setting NULL
func TestUserRepo_UpdateUser_ClearFavoriteExpenseID(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Email: "clr@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	// Clear by setting nil
	u.FavoriteExpenseID = nil
	require.NoError(t, repo.UpdateUser(context.Background(), u))

	got, _ := repo.GetUserByID(context.Background(), u.ID)
	assert.Nil(t, got.FavoriteExpenseID)
}

// WISH-004, EXP-005: ON DELETE SET NULL cascade for active_wish_id and favorite_expense_id
func TestUserRepo_OnDeleteSetNull_ActiveWish(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewUserRepository(db)
	itemRepo := sqlite.NewItemRepository(db)

	u := entity.User{ID: uuid.New(), Email: "cas@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, repo.CreateUser(context.Background(), u))

	// Create a wish item
	wish := entity.Item{
		ID: uuid.New(), UserID: u.ID, Title: "Big Purchase",
		Price: 50000, Currency: "RUB", CreatedAt: time.Now(), Type: entity.Wish,
	}
	require.NoError(t, itemRepo.AddItem(context.Background(), wish))

	// Set it as active wish
	u.ActiveWishID = &wish.ID
	require.NoError(t, repo.UpdateUser(context.Background(), u))

	// Delete the item — ON DELETE SET NULL should fire
	require.NoError(t, itemRepo.DeleteItem(context.Background(), u.ID, wish.ID))

	// Verify cascade: active_wish_id is now NULL
	got, err := repo.GetUserByID(context.Background(), u.ID)
	require.NoError(t, err)
	assert.Nil(t, got.ActiveWishID, "active_wish_id must be NULL after item deletion")
}

// ─── ItemRepository ───────────────────────────────────────────────────────────

func TestItemRepo_AddAndList(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewItemRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{
		ID: userID, Email: "i@test.ru", PasswordHash: "h", SalaryCurrency: "RUB",
	})

	item := testutil.WishFixture(userID, "iPhone", 99000, "RUB")
	require.NoError(t, repo.AddItem(context.Background(), item))

	items, err := repo.ListItemsByUserAndType(context.Background(), userID, entity.Wish)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "iPhone", items[0].Title)
	assert.InDelta(t, 99000.0, items[0].Price, 0.01)
}

// EXP-002: Recurring expense fields persisted correctly
func TestItemRepo_RecurringExpense_Persistence(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewItemRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "r@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	item := testutil.RecurringExpenseFixture(userID, "Netflix", 799, entity.PeriodMonthly, 0)
	require.NoError(t, repo.AddItem(context.Background(), item))

	items, _ := repo.ListItemsByUserAndType(context.Background(), userID, entity.Expense)
	require.Len(t, items, 1)
	assert.Equal(t, entity.ExpenseKindRecurring, items[0].ExpenseKind)
	assert.Equal(t, entity.PeriodMonthly, items[0].Period)
	assert.Equal(t, 0, items[0].PeriodDays)
}

// EXP-003: every_n_days with period_days
func TestItemRepo_EveryNDays_Persistence(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewItemRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "n@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	item := testutil.RecurringExpenseFixture(userID, "Haircut", 500, entity.PeriodEveryNDays, 14)
	require.NoError(t, repo.AddItem(context.Background(), item))

	items, _ := repo.ListItemsByUserAndType(context.Background(), userID, entity.Expense)
	require.Len(t, items, 1)
	assert.Equal(t, entity.PeriodEveryNDays, items[0].Period)
	assert.Equal(t, 14, items[0].PeriodDays)
}

// WISH-003: Delete item
func TestItemRepo_Delete(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewItemRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "d@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	item := testutil.WishFixture(userID, "Bike", 30000, "RUB")
	require.NoError(t, repo.AddItem(context.Background(), item))

	require.NoError(t, repo.DeleteItem(context.Background(), userID, item.ID))

	items, _ := repo.ListItemsByUserAndType(context.Background(), userID, entity.Wish)
	assert.Empty(t, items)
}

// NEG-WISH-005
func TestItemRepo_Delete_NotFound(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewItemRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "df@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	err := repo.DeleteItem(context.Background(), userID, uuid.New())
	assert.ErrorIs(t, err, apperrors.ErrItemNotFound)
}

// SEC-003: user cannot delete another user's item
func TestItemRepo_Delete_WrongOwner(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewItemRepository(db)
	ownerID := uuid.New()
	attackerID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: ownerID, Email: "own@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})
	testutil.InsertUser(t, db, entity.User{ID: attackerID, Email: "atk@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	item := testutil.WishFixture(ownerID, "Secret", 1000, "RUB")
	require.NoError(t, repo.AddItem(context.Background(), item))

	err := repo.DeleteItem(context.Background(), attackerID, item.ID)
	assert.ErrorIs(t, err, apperrors.ErrItemNotFound,
		"item exists but wrong owner — should appear as not found")
}

// Items list returns empty slice (not nil) when no items
func TestItemRepo_List_EmptyResult(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewItemRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "emp@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	items, err := repo.ListItemsByUserAndType(context.Background(), userID, entity.Wish)
	require.NoError(t, err)
	assert.NotNil(t, items, "should return empty slice, not nil")
	assert.Empty(t, items)
}

// ─── SessionRepository ────────────────────────────────────────────────────────

func TestSessionRepo_CreateAndGet(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewSessionRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "ses@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	s := entity.Session{
		TokenHash: "abc123hash",
		UserID:    userID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	require.NoError(t, repo.CreateSession(context.Background(), s))

	got, err := repo.GetByTokenHash(context.Background(), "abc123hash")
	require.NoError(t, err)
	assert.Equal(t, userID, got.UserID)
	assert.False(t, got.IsExpired())
}

func TestSessionRepo_GetByTokenHash_NotFound(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewSessionRepository(db)

	_, err := repo.GetByTokenHash(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, apperrors.ErrSessionNotFound)
}

// AUTH-003
func TestSessionRepo_Delete(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewSessionRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "sd@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	s := entity.Session{TokenHash: "delhash", UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, repo.CreateSession(context.Background(), s))

	require.NoError(t, repo.DeleteSession(context.Background(), "delhash"))
	_, err := repo.GetByTokenHash(context.Background(), "delhash")
	assert.ErrorIs(t, err, apperrors.ErrSessionNotFound)
}

// AUTH-006
func TestSessionRepo_DeleteExpired(t *testing.T) {
	db := testutil.NewDB(t)
	repo := sqlite.NewSessionRepository(db)
	userID := uuid.New()
	testutil.InsertUser(t, db, entity.User{ID: userID, Email: "exp@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"})

	active := entity.Session{TokenHash: "activehash", UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}
	expired := entity.Session{TokenHash: "expiredhash", UserID: userID, ExpiresAt: time.Now().Add(-time.Hour)}
	require.NoError(t, repo.CreateSession(context.Background(), active))
	require.NoError(t, repo.CreateSession(context.Background(), expired))

	require.NoError(t, repo.DeleteExpiredSessions(context.Background()))

	_, errActive := repo.GetByTokenHash(context.Background(), "activehash")
	assert.NoError(t, errActive, "active session must survive cleanup")

	_, errExpired := repo.GetByTokenHash(context.Background(), "expiredhash")
	assert.ErrorIs(t, errExpired, apperrors.ErrSessionNotFound, "expired session must be deleted")
}

// INT-006: User deletion cascades to sessions
func TestSessionRepo_Cascade_UserDelete(t *testing.T) {
	db := testutil.NewDB(t)
	sessionRepo := sqlite.NewSessionRepository(db)
	userRepo := sqlite.NewUserRepository(db)

	u := entity.User{ID: uuid.New(), Email: "casc@test.ru", PasswordHash: "h", SalaryCurrency: "RUB"}
	require.NoError(t, userRepo.CreateUser(context.Background(), u))

	s := entity.Session{TokenHash: "willbedel", UserID: u.ID, ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, sessionRepo.CreateSession(context.Background(), s))

	// Delete user → ON DELETE CASCADE removes sessions
	require.NoError(t, userRepo.DeleteUser(context.Background(), u.ID))

	_, err := sessionRepo.GetByTokenHash(context.Background(), "willbedel")
	assert.ErrorIs(t, err, apperrors.ErrSessionNotFound,
		"session must be removed when user is deleted (ON DELETE CASCADE)")
}

// Session.IsExpired()
func TestSession_IsExpired(t *testing.T) {
	active := entity.Session{ExpiresAt: time.Now().Add(time.Hour)}
	assert.False(t, active.IsExpired())

	expired := entity.Session{ExpiresAt: time.Now().Add(-time.Second)}
	assert.True(t, expired.IsExpired())
}
