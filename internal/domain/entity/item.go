package entity

import (
	"time"

	"github.com/google/uuid"
)

type ItemType string

const (
	Wish    ItemType = "wish"
	Expense ItemType = "expense"
)

// ExpenseKind distinguishes one-time from recurring expenses.
// Wishes always have an empty ExpenseKind.
type ExpenseKind string

const (
	ExpenseKindNone      ExpenseKind = ""
	ExpenseKindOneTime   ExpenseKind = "one_time"
	ExpenseKindRecurring ExpenseKind = "recurring"
)

// ExpenseCategory is a human-readable grouping for expenses.
type ExpenseCategory string

const (
	// One-time categories
	CategoryFood          ExpenseCategory = "food"
	CategoryTransport     ExpenseCategory = "transport"
	CategoryClothing      ExpenseCategory = "clothing"
	CategoryEntertainment ExpenseCategory = "entertainment"
	CategoryHealth        ExpenseCategory = "health"
	CategoryGifts         ExpenseCategory = "gifts"
	// Recurring categories
	CategoryLoan         ExpenseCategory = "loan"
	CategorySubscription ExpenseCategory = "subscription"
	CategoryUtilities    ExpenseCategory = "utilities"
	CategoryInternet     ExpenseCategory = "internet"
	CategoryRent         ExpenseCategory = "rent"
	CategoryInsurance    ExpenseCategory = "insurance"
	CategoryGym          ExpenseCategory = "gym"
	CategoryEducation    ExpenseCategory = "education"
	// Generic fallback
	CategoryOther ExpenseCategory = "other"
)

// RecurringPeriod defines how often a recurring expense is paid.
type RecurringPeriod string

const (
	PeriodNone       RecurringPeriod = ""
	PeriodWeekly     RecurringPeriod = "weekly"       // every 7 days
	PeriodMonthly    RecurringPeriod = "monthly"      // every 30 days (calendar month)
	PeriodEveryNDays RecurringPeriod = "every_n_days" // custom interval, see PeriodDays
)

// ItemSource indicates how an item was created.
type ItemSource string

const (
	SourceManual ItemSource = "manual" // added by the user directly
	SourceAudit  ItemSource = "audit"  // added via the financial audit wizard
	SourceImport ItemSource = "import" // pre-filled from a marketplace URL
)

type Item struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Title     string
	Price     float64
	Currency  string
	CreatedAt time.Time
	Type      ItemType

	// Expense-only fields (zero-valued for wishes)
	ExpenseKind ExpenseKind
	Category    ExpenseCategory
	Period      RecurringPeriod
	PeriodDays  int // used when Period == PeriodEveryNDays; 0 otherwise

	Source ItemSource
}

// DaysPerPeriod returns how many days one period cycle covers.
// Returns 0 for non-recurring items or when period is unknown.
func (it Item) DaysPerPeriod() int {
	switch it.Period {
	case PeriodWeekly:
		return 7
	case PeriodMonthly:
		return 30
	case PeriodEveryNDays:
		if it.PeriodDays > 0 {
			return it.PeriodDays
		}
	}
	return 0
}

// MonthlyEquivalent converts the item price to a monthly amount in its own currency.
// Returns 0 for one-time items or items with unknown period.
func (it Item) MonthlyEquivalent() float64 {
	days := it.DaysPerPeriod()

	if days <= 0 {
		return 0
	}

	return it.Price * 30.0 / float64(days)
}
