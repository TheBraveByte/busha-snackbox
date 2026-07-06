package busha

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return NewClient(ClientOptions{
		BaseURL:   srv.URL,
		SecretKey: "sk_test_123",
		PublicKey: "pk_test_456",
	})
}

func TestAuthHeadersAndEnvelopeParsing(t *testing.T) {
	cases := []struct {
		name          string
		method, path  string
		wantBearer    bool
		wantPublicKey bool
		respStatus    int
		respBody      string
		wantErr       bool
		wantErrIs     func(error) bool
	}{
		{
			name:          "balances list includes Bearer only",
			method:        "GET",
			path:          "/v1/balances",
			wantBearer:    true,
			wantPublicKey: false,
			respStatus:    200,
			respBody:      `{"data":[{"id":"bal_1","currency":"NGN","amount":"100"}]}`,
		},
		{
			// Payment requests authenticate with the public key ONLY. Sending a
			// Bearer token to this endpoint returns 401 (see BUSHA_API_AUDIT.md).
			name:          "payment requests use public key only, no bearer",
			method:        "POST",
			path:          "/v1/payments/requests",
			wantBearer:    false,
			wantPublicKey: true,
			respStatus:    200,
			respBody:      `{"data":{"id":"pr_1","status":"pending","source_amount":"100","source_currency":"NGN","checkout_url":"https://x"}}`,
		},
		{
			name:       "404 parses envelope error",
			method:     "GET",
			path:       "/v1/customers/missing",
			respStatus: 404,
			respBody:   `{"error":{"name":"not_found","message":"customer not found"}}`,
			wantErr:    true,
			wantErrIs:  IsNotFound,
		},
		{
			name:       "400 validation error",
			method:     "POST",
			path:       "/v1/customers",
			respStatus: 400,
			respBody:   `{"error":{"name":"schema_validation_error","message":"missing properties"}}`,
			wantErr:    true,
			wantErrIs:  IsValidation,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("Authorization"); tc.wantBearer && got != "Bearer sk_test_123" {
					t.Errorf("Authorization header = %q, want Bearer sk_test_123", got)
				}
				if got := r.Header.Get("X-BU-PUBLIC-KEY"); tc.wantPublicKey {
					if got != "pk_test_456" {
						t.Errorf("X-BU-PUBLIC-KEY = %q, want pk_test_456", got)
					}
				} else if got != "" {
					t.Errorf("X-BU-PUBLIC-KEY = %q, want empty", got)
				}
				w.WriteHeader(tc.respStatus)
				_, _ = w.Write([]byte(tc.respBody))
			})

			ctx := context.Background()
			var err error
			switch {
			case tc.path == "/v1/balances":
				_, err = c.Balances.List(ctx)
			case tc.path == "/v1/payments/requests":
				_, err = c.PaymentRequests.Create(ctx, PaymentRequestInput{SourceCurrency: "NGN", TargetCurrency: "USD"})
			case tc.path == "/v1/customers/missing":
				_, err = c.Customers.Get(ctx, "missing")
			case tc.path == "/v1/customers":
				_, err = c.Customers.Create(ctx, CustomerInput{Email: "x@y.z"})
			}
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tc.wantErrIs != nil && !tc.wantErrIs(err) {
					t.Errorf("error did not match helper: %v", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestWithProfileID(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-BU-PROFILE-ID"); got != "CUS_abc" {
			t.Errorf("X-BU-PROFILE-ID = %q, want CUS_abc", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id": "qt_1", "source_currency": "USDT", "target_currency": "NGN",
				"source_amount": "10", "target_amount": "16000",
			},
		})
	})
	_, err := c.Quotes.Create(context.Background(),
		QuoteInput{SourceCurrency: "USDT", TargetCurrency: "NGN", SourceAmount: "10"},
		WithProfileID("CUS_abc"),
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestUnauthenticatedQuoteStripsHeaders(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("expected no Authorization header, got %q", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`{"data":{"id":"qt_pub","source_currency":"BTC","target_currency":"USD","source_amount":"100","target_amount":"6000000"}}`))
	})
	if _, err := c.Quotes.CreateUnauthenticated(context.Background(),
		QuoteInput{SourceCurrency: "BTC", TargetCurrency: "USD", SourceAmount: "100"}); err != nil {
		t.Fatal(err)
	}
}
