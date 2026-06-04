package importer

// Product — результат парсинга страницы маркетплейса.
// Намеренно не является доменной сущностью Item:
// пользователь должен подтвердить данные перед созданием цели.
//
// Price хранится как float64 — для MVP приемлемо.
// В продакшне стоит перейти на int64 (копейки).
type Product struct {
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
	Category string  `json:"category"`
	ImageURL string  `json:"image_url,omitempty"`
	URL      string  `json:"url"`
	Source   string  `json:"source"`
}
