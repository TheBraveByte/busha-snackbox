package types

// Entry is one row in the activity ledger, flattened for the UI.
type Entry struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Status      string `json:"status"`
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	Direction   string `json:"direction"` // "credit" or "debit"
	Description string `json:"description,omitempty"`
	Detail      string `json:"detail,omitempty"`
	Reference   string `json:"reference,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

type Ledger struct {
	Entries    []Entry `json:"entries"`
	NextCursor string  `json:"nextCursor,omitempty"`
}
