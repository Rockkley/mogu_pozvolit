package importer

type Product struct {
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	Currency string  `json:"currency"`
	Category string  `json:"category"`

	URL    string `json:"url"`
	Source string `json:"source"`
}
