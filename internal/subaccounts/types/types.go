package types

// Account is a Busha customer presented as a Snack Box sub-account.
type Account struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt,omitempty"`
}

type BalanceLine struct {
	Currency   string `json:"currency"`
	Amount     string `json:"amount"`
	FiatAmount string `json:"fiatAmount,omitempty"`
}
