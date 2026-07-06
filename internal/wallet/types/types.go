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

// DepositAddress is a crypto address the merchant can be paid into, with the QR
// and network details needed to actually receive funds.
type DepositAddress struct {
	Currency       string `json:"currency"`
	Network        string `json:"network,omitempty"`
	Address        string `json:"address"`
	QRData         string `json:"qrData,omitempty"`
	MinimumDeposit string `json:"minimumDeposit,omitempty"`
}

type Snapshot struct {
	Balances         []BalanceLine    `json:"balances"`
	DepositAddresses []DepositAddress `json:"depositAddresses"`
	VirtualAccount   *VirtualAccount  `json:"virtualAccount,omitempty"`
}
