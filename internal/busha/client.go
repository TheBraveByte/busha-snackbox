package busha

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ClientOptions struct {
	BaseURL    string
	SecretKey  string
	PublicKey  string
	HTTPClient *http.Client
	Logger     *slog.Logger
}

type Client struct {
	baseURL   string
	secretKey string
	publicKey string
	http      *http.Client
	log       *slog.Logger

	Customers       *CustomersClient
	Balances        *BalancesClient
	Currencies      *CurrenciesClient
	Pairs           *PairsClient
	Addresses       *AddressesClient
	VBAN            *VBANClient
	Banks           *BanksClient
	Countries       *CountriesClient
	Quotes          *QuotesClient
	Recipients      *RecipientsClient
	Transfers       *TransfersClient
	Transactions    *TransactionsClient
	PaymentLinks    *PaymentLinksClient
	PaymentRequests *PaymentRequestsClient
	Files           *FilesClient
	Merchants       *MerchantsClient
	Validate        *ValidateClient
	Pay             *PayClient
}

func NewClient(opts ClientOptions) *Client {
	hc := opts.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}
	c := &Client{
		baseURL:   strings.TrimRight(opts.BaseURL, "/"),
		secretKey: opts.SecretKey,
		publicKey: opts.PublicKey,
		http:      hc,
		log:       log,
	}
	c.Customers = &CustomersClient{c: c}
	c.Balances = &BalancesClient{c: c}
	c.Currencies = &CurrenciesClient{c: c}
	c.Pairs = &PairsClient{c: c}
	c.Addresses = &AddressesClient{c: c}
	c.VBAN = &VBANClient{c: c}
	c.Banks = &BanksClient{c: c}
	c.Countries = &CountriesClient{c: c}
	c.Quotes = &QuotesClient{c: c}
	c.Recipients = &RecipientsClient{c: c}
	c.Transfers = &TransfersClient{c: c}
	c.Transactions = &TransactionsClient{c: c}
	c.PaymentLinks = &PaymentLinksClient{c: c}
	c.PaymentRequests = &PaymentRequestsClient{c: c}
	c.Files = &FilesClient{c: c}
	c.Merchants = &MerchantsClient{c: c}
	c.Validate = &ValidateClient{c: c}
	c.Pay = &PayClient{c: c}
	return c
}

func (c *Client) needsPublicKey(path string) bool {
	switch {
	case strings.HasPrefix(path, "/v1/payments/requests"):
		return true
	case path == "/v1/merchants":
		return true
	}
	return false
}

type envelope[T any] struct {
	Data       *T          `json:"data"`
	Error      *APIError   `json:"error,omitempty"`
	Pagination *Pagination `json:"pagination,omitempty"`
}

func do[T any](ctx context.Context, c *Client, method, path string, body any, query url.Values, opts ...RequestOption) (*T, error) {
	out, _, err := doWithPagination[T](ctx, c, method, path, body, query, opts...)
	return out, err
}

func doWithPagination[T any](ctx context.Context, c *Client, method, path string, body any, query url.Values, opts ...RequestOption) (*T, *Pagination, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, nil, err
		}
		rdr = bytes.NewReader(b)
	}

	full := c.baseURL + path
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, full, rdr)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.needsPublicKey(path) {
		if c.publicKey != "" {
			req.Header.Set("X-BU-PUBLIC-KEY", c.publicKey)
		}
	} else if c.secretKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.secretKey)
	}
	for _, o := range opts {
		o(req)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, WrapError(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	reqID := resp.Header.Get("X-Request-ID")

	if resp.StatusCode >= 400 {
		var env envelope[json.RawMessage]
		_ = json.Unmarshal(raw, &env)
		if env.Error != nil {
			env.Error.StatusCode = resp.StatusCode
			env.Error.RequestID = reqID
			return nil, nil, env.Error
		}
		return nil, nil, &APIError{Name: "http_error", Message: string(raw), StatusCode: resp.StatusCode, RequestID: reqID}
	}

	if len(raw) == 0 {
		return nil, nil, nil
	}
	env := envelope[T]{}
	if err := json.Unmarshal(raw, &env); err != nil {
		// fall back: response may not be enveloped
		var out T
		if err2 := json.Unmarshal(raw, &out); err2 != nil {
			return nil, nil, err
		}
		return &out, nil, nil
	}
	if env.Data == nil {
		var out T
		_ = json.Unmarshal(raw, &out)
		return &out, env.Pagination, nil
	}
	return env.Data, env.Pagination, nil
}
