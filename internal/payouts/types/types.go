package types

type ResolveRequest struct {
	AccountNumber string `json:"accountNumber"`
	BankCode      string `json:"bankCode"`
}

type ResolveResponse struct {
	AccountName string `json:"accountName"`
}

type CreateRecipientRequest struct {
	AccountNumber string `json:"accountNumber"`
	BankCode      string `json:"bankCode"`
	BankName      string `json:"bankName"`
	AccountName   string `json:"accountName"`
	Currency      string `json:"currency"`
}

type CreateRecipientResponse struct {
	RecipientID string `json:"recipientId"`
}

type PayoutRequest struct {
	RecipientID string `json:"recipientId"`
	Amount      string `json:"amount"`
}

type PayoutResponse struct {
	TransferID string `json:"transferId"`
	Status     string `json:"status"`
	QuoteID    string `json:"quoteId"`
}

type BankSummary struct {
	Code string `json:"code"`
	Name string `json:"name"`
}
