package tests

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mogu_pozvolit/internal/domain/apperrors"
	"mogu_pozvolit/internal/domain/usecase/dto"
	userUC "mogu_pozvolit/internal/domain/usecase/user"
	"mogu_pozvolit/internal/testutil"
)

func newUserUsecase(repo *testutil.MockUserRepository) *userUC.UserUsecase {
	return userUC.New(repo)
}

// AUTH-001
func TestCreateUser_Success(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)

	id, err := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "Иван",
		Email:    "ivan@test.ru",
		Password: "password123",
	})

	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)

	u, ok := repo.Get(id)
	require.True(t, ok)
	assert.Equal(t, "Иван", u.Nickname)
	assert.Equal(t, "ivan@test.ru", u.Email)
	assert.NotEmpty(t, u.PasswordHash)
	assert.NotEqual(t, "password123", u.PasswordHash, "password must be hashed")
	assert.Equal(t, "RUB", u.SalaryCurrency)
	assert.Equal(t, 0.0, u.Salary)
}

// NEG-AUTH-001
func TestCreateUser_DuplicateEmail_ReturnsConflict(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)

	_, err := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "First", Email: "dup@test.ru", Password: "password123",
	})
	require.NoError(t, err)

	_, err = uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "Second", Email: "dup@test.ru", Password: "password456",
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrEmailTaken)
}

// BOUND-004..007
func TestCreateUser_Validation(t *testing.T) {
	cases := []struct {
		name    string
		d       dto.CreateUserDTO
		wantErr bool
		errMsg  string
	}{
		{
			"empty nickname",
			dto.CreateUserDTO{Nickname: "", Email: "a@b.c", Password: "password1"},
			true, "nickname must be at least 1 character",
		},
		{
			"one char nickname valid",
			dto.CreateUserDTO{Nickname: "A", Email: "a@b.c", Password: "password1"},
			false, "",
		},
		{
			"invalid email",
			dto.CreateUserDTO{Nickname: "A", Email: "notanemail", Password: "password1"},
			true, "email format is invalid",
		},
		{
			"password too short (7 chars)",
			dto.CreateUserDTO{Nickname: "A", Email: "a@b.c", Password: "1234567"},
			true, "password must be at least 8 characters",
		},
		{
			"password exactly 8 chars",
			dto.CreateUserDTO{Nickname: "A", Email: "a@b.c", Password: "12345678"},
			false, "",
		},
		{
			"BOUND-003: 8 cyrillic chars",
			dto.CreateUserDTO{Nickname: "A", Email: "a@b.c", Password: "пароль12"},
			false, "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := testutil.NewMockUserRepository()
			uc := newUserUsecase(repo)
			_, err := uc.CreateUser(context.Background(), tc.d)
			if tc.wantErr {
				require.Error(t, err)
				if tc.errMsg != "" {
					assert.Contains(t, err.Error(), tc.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// SET-001
func TestUpdateUserProfile_Nickname(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)

	id, _ := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "Old", Email: "upd@test.ru", Password: "password123",
	})

	newName := "NewName"
	err := uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{
		Nickname: &newName,
	})
	require.NoError(t, err)

	profile, err := uc.GetUserByID(context.Background(), id)
	require.NoError(t, err)
	assert.Equal(t, "NewName", profile.Nickname)
}

// SET-002
func TestUpdateUserProfile_Salary(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)
	id, _ := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "A", Email: "sal@test.ru", Password: "password123",
	})

	salary := 150000.0
	cur := "USD"
	err := uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{
		Salary:         &salary,
		SalaryCurrency: &cur,
	})
	require.NoError(t, err)

	profile, _ := uc.GetUserByID(context.Background(), id)
	assert.InDelta(t, 150000.0, profile.Salary, 0.01)
	assert.Equal(t, "USD", profile.SalaryCurrency)
}

// NEG-USR-001
func TestUpdateUserProfile_EmptyNickname(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)
	id, _ := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "A", Email: "e@test.ru", Password: "password123",
	})
	empty := ""
	err := uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{
		Nickname: &empty,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "nickname")
}

// NEG-USR-003
func TestUpdateUserProfile_NegativeSalary(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)
	id, _ := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "A", Email: "e@test.ru", Password: "password123",
	})
	neg := -1.0
	err := uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{
		Salary: &neg,
	})
	require.Error(t, err)
}

// NEG-USR-004
func TestUpdateUserProfile_InvalidFavoriteExpenseUUID(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)
	id, _ := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "A", Email: "e@test.ru", Password: "password123",
	})
	bad := "not-a-uuid"
	err := uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{
		FavoriteExpenseID: &bad,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "favorite_expense_id")
}

// API-PATCH-003: empty string clears FK
func TestUpdateUserProfile_ClearFavoriteExpenseID(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)
	id, _ := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "A", Email: "e@test.ru", Password: "password123",
	})

	// First set a valid UUID
	validID := uuid.New().String()
	_ = uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{
		FavoriteExpenseID: &validID,
	})

	// Then clear it
	empty := ""
	err := uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{
		FavoriteExpenseID: &empty,
	})
	require.NoError(t, err)

	profile, _ := uc.GetUserByID(context.Background(), id)
	assert.Empty(t, profile.FavoriteExpenseID)
}

// API-PATCH-002: empty patch body is no-op
func TestUpdateUserProfile_EmptyPatch_IsNoOp(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)
	id, _ := uc.CreateUser(context.Background(), dto.CreateUserDTO{
		Nickname: "Original", Email: "noop@test.ru", Password: "password123",
	})

	err := uc.UpdateUserProfile(context.Background(), id, dto.UpdateUserProfileDTO{})
	require.NoError(t, err)

	profile, _ := uc.GetUserByID(context.Background(), id)
	assert.Equal(t, "Original", profile.Nickname)
}

// GetUserByID: not found
func TestGetUserByID_NotFound(t *testing.T) {
	repo := testutil.NewMockUserRepository()
	uc := newUserUsecase(repo)

	_, err := uc.GetUserByID(context.Background(), uuid.New())
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrUserNotFound)
}
