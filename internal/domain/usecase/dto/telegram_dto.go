package dto

// TelegramAuthDTO carries the data sent by the Telegram Login Widget.
// Field names match the Telegram specification exactly so they can be
// decoded directly from the widget's JSON callback payload.
//
// Reference: https://core.telegram.org/widgets/login
type TelegramAuthDTO struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"` // optional
	Username  string `json:"username"`  // optional, without "@"
	PhotoURL  string `json:"photo_url"` // optional
	AuthDate  int64  `json:"auth_date"` // Unix timestamp
	Hash      string `json:"hash"`      // HMAC-SHA256 signature
}
