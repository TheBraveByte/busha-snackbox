package types

// Profile is the signed-in storefront customer, backed by a Busha customer.
type Profile struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

type SignInRequest struct {
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type BalanceLine struct {
	Currency   string `json:"currency"`
	Amount     string `json:"amount"`
	FiatAmount string `json:"fiatAmount,omitempty"`
}

type DepositAddress struct {
	Currency string `json:"currency"`
	Network  string `json:"network,omitempty"`
	Address  string `json:"address"`
	QRData   string `json:"qrData,omitempty"`
}

type Wallet struct {
	Balances         []BalanceLine    `json:"balances"`
	DepositAddresses []DepositAddress `json:"depositAddresses"`
}

type LedgerEntry struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	Direction   string `json:"direction"`
	Description string `json:"description,omitempty"`
	Detail      string `json:"detail,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

type Rate struct {
	Pair      string `json:"pair"`
	Base      string `json:"base"`
	Counter   string `json:"counter"`
	BuyPrice  string `json:"buyPrice"`
	SellPrice string `json:"sellPrice"`
}

type PreviewRequest struct {
	SourceCurrency string `json:"sourceCurrency"`
	TargetCurrency string `json:"targetCurrency"`
	SourceAmount   string `json:"sourceAmount"`
}

type Fee struct {
	Name     string `json:"name"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type Preview struct {
	SourceCurrency string `json:"sourceCurrency"`
	TargetCurrency string `json:"targetCurrency"`
	SourceAmount   string `json:"sourceAmount"`
	TargetAmount   string `json:"targetAmount"`
	Rate           string `json:"rate"`
	RateExplained  string `json:"rateExplained"`
	Fees           []Fee  `json:"fees"`
}

type Convert struct {
	QuoteID    string `json:"quoteId"`
	TransferID string `json:"transferId"`
	Status     string `json:"status"`
}
