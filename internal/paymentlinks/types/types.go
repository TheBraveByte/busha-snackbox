package types

type CreateRequest struct {
	Name         string `json:"name"`
	Title        string `json:"title"`
	Description  string `json:"description"`
	Amount       string `json:"amount"`
	Currency     string `json:"currency"`
	OneTime      bool   `json:"oneTime"`
	RequireEmail bool   `json:"requireEmail"`
}

type CreateResponse struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Status string `json:"status"`
}

type Details struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	Status        string `json:"status"`
	Currency      string `json:"currency"`
	Amount        string `json:"amount"`
	URL           string `json:"url"`
	RequestsCount int    `json:"requestsCount"`
}
