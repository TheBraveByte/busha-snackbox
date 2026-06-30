package types

type BalanceLine struct {
	Currency  string `json:"currency"`
	Amount    string `json:"amount"`
	FiatValue string `json:"fiatValue,omitempty"`
}

type VirtualAccount struct {
	Bank          string `json:"bank"`
	AccountNumber string `json:"accountNumber"`
	AccountName   string `json:"accountName"`
}

type Snapshot struct {
	Balances         []BalanceLine     `json:"balances"`
	DepositAddresses map[string]string `json:"depositAddresses"`
	VirtualAccount   *VirtualAccount   `json:"virtualAccount,omitempty"`
}
