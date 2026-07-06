package types

type Rate struct {
	Pair      string `json:"pair"`
	Base      string `json:"base"`
	Counter   string `json:"counter"`
	BuyPrice  string `json:"buyPrice"`
	SellPrice string `json:"sellPrice"`
	BuyOK     bool   `json:"buySupported"`
	SellOK    bool   `json:"sellSupported"`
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
	QuoteID        string `json:"quoteId"`
	SourceCurrency string `json:"sourceCurrency"`
	TargetCurrency string `json:"targetCurrency"`
	SourceAmount   string `json:"sourceAmount"`
	TargetAmount   string `json:"targetAmount"`
	Rate           string `json:"rate"`
	RateExplained  string `json:"rateExplained"`
	Fees           []Fee  `json:"fees"`
	ExpiresAt      string `json:"expiresAt,omitempty"`
}

// ExecuteRequest converts and pays out to a recipient. A recipient is required:
// a source==destination (self) conversion is rejected by Busha as a self-transfer.
type ExecuteRequest struct {
	SourceCurrency string `json:"sourceCurrency"`
	TargetCurrency string `json:"targetCurrency"`
	SourceAmount   string `json:"sourceAmount"`
	RecipientID    string `json:"recipientId"`
}

type Execute struct {
	QuoteID    string `json:"quoteId"`
	TransferID string `json:"transferId"`
	Status     string `json:"status"`
}
