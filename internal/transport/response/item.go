package response

type ItemOut struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	CreatedAt   int64   `json:"created_at"`
	PriceBase   float64 `json:"price_base"`
	ExpenseKind string  `json:"expense_kind,omitempty"`
	Category    string  `json:"category,omitempty"`
	Period      string  `json:"period,omitempty"`
	PeriodDays  int     `json:"period_days,omitempty"`
	Source      string  `json:"source,omitempty"`
}
