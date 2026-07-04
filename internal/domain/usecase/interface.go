package usecase

import (
	"context"
	"github.com/google/uuid"
	authUC "mogu_pozvolit/internal/domain/usecase/auth"
	"mogu_pozvolit/internal/domain/usecase/dto"
	itemUC "mogu_pozvolit/internal/domain/usecase/item_list"
	userUC "mogu_pozvolit/internal/domain/usecase/user"
)

var _ UserService = (*userUC.UserUsecase)(nil)
var _ AuthService = (*authUC.AuthUsecase)(nil)
var _ ItemListService = (*itemUC.ItemListUsecase)(nil)

type UserService interface {
	CreateUser(ctx context.Context, d dto.CreateUserDTO) (uuid.UUID, error)
	DeleteUser(ctx context.Context, userID uuid.UUID) error
	UpdateUserProfile(ctx context.Context, userID uuid.UUID, d dto.UpdateUserProfileDTO) error
	GetUserByEmail(ctx context.Context, email string) (dto.UserProfileDTO, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (dto.UserProfileDTO, error)

	// ResetPassword generates and persists a new random password for the account
	// with the given email. Returns ("", "") when no account matches — the caller
	// cannot distinguish the two outcomes to prevent email enumeration.
	// The caller is responsible for delivering newPassword to userEmail (e.g. SMTP).
	ResetPassword(ctx context.Context, email string) (newPassword, userEmail string, err error)

	// ChangePassword verifies the old password and replaces it with newPassword.
	ChangePassword(ctx context.Context, userID uuid.UUID, d dto.ChangePasswordDTO) error
}

type AuthService interface {
	Login(ctx context.Context, d dto.LoginDTO) (token string, userID uuid.UUID, nickname string, err error)
	Logout(ctx context.Context, token string) error
	ValidateToken(ctx context.Context, token string) (uuid.UUID, error)

	// LoginWithTelegram authenticates (or auto-registers) a user via the
	// Telegram Login Widget. Verifies the HMAC-SHA256 signature before proceeding.
	// If no user is linked to the given telegram_id, a new account is created
	// with the Telegram profile data and an empty password.
	LoginWithTelegram(ctx context.Context, d dto.TelegramAuthDTO) (token string, userID uuid.UUID, nickname string, err error)

	// LinkTelegram associates a Telegram account with an existing authenticated user.
	// Returns ErrTelegramIDTaken if the Telegram account is already linked to another user.
	LinkTelegram(ctx context.Context, userID uuid.UUID, d dto.TelegramAuthDTO) error

	// UnlinkTelegram removes the Telegram association from a user. When the
	// account has no password yet, d.Email/d.Password are required and are
	// set atomically with the unlink so the user keeps a way to log back in
	// (no logout is triggered either way — see AuthUsecase.UnlinkTelegram).
	// Returns a ValidationError if those are missing/invalid in that case, or
	// ErrEmailTaken if the requested email belongs to a different account.
	UnlinkTelegram(ctx context.Context, userID uuid.UUID, d dto.UnlinkTelegramDTO) error
}

type ItemListService interface {
	AddWish(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error)
	AddExpense(ctx context.Context, userID uuid.UUID, d dto.AddItemDTO) (uuid.UUID, error)
	ListWishes(ctx context.Context, userID uuid.UUID, q itemUC.ListQuery) (itemUC.ListResult, error)
	ListExpenses(ctx context.Context, userID uuid.UUID, q itemUC.ListQuery) (itemUC.ListResult, error)
	DeleteWish(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
	DeleteExpense(ctx context.Context, userID uuid.UUID, itemID uuid.UUID) error
	// Calculate uses TabAll for backwards compatibility (home screen orange block).
	Calculate(ctx context.Context, userID uuid.UUID, q itemUC.ListQuery) (*itemUC.CalculateResult, error)
	// CalculateWithTab filters equivalents by expense tab (all/one_time/recurring).
	CalculateWithTab(ctx context.Context, userID uuid.UUID, q itemUC.CalculateQuery) (*itemUC.CalculateResult, error)
	SupportedCurrencies(ctx context.Context, base string) ([]string, error)
	// GetExchangeRates returns the fx rates map for the given base currency.
	// Rates have the form: 1 base = rates[target] units of target.
	// Used by the /currencies endpoint to expose rates to the frontend.
	GetExchangeRates(ctx context.Context, base string) (map[string]float64, error)
}
