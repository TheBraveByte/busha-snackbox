package busha

// Money is the shape Busha uses for every monetary value: an amount plus its
// currency, and sometimes a fiat equivalent. The API returns these as objects,
// not bare strings — modelling them as strings silently breaks JSON decoding.
type Money struct {
	Amount   string `json:"amount"`
	Currency string `json:"currency,omitempty"`
	Fiat     *Money `json:"fiat,omitempty"`
}
