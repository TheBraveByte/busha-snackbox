# Busha API Integration Flows

## Architecture Overview

Snackbox is a single-binary Go application that demonstrates Busha's payment infrastructure. All HTML/CSS/JS is compiled into the binary via `go:embed` and served through Go `html/template`. No external build tools, no separate frontend process.

```
snackbox/
├── cmd/server/main.go          # Entry point, env loading, DI wiring
├── internal/
│   ├── busha/                  # Busha API client (typed methods per resource)
│   ├── server/
│   │   ├── server.go           # HTTP server, chi router, middleware
│   │   ├── middleware.go       # Rate limiting + body size limit
│   │   ├── idempotency.go     # Idempotency middleware for POST endpoints
│   │   └── web.go              # Template rendering, embed integration
│   ├── catalog/                # In-memory product catalog
│   ├── orders/                 # Order management + payment requests
│   ├── wallet/                 # Balance aggregation + addresses + VBAN
│   ├── payouts/                # Bank resolution + recipient + quote + transfer
│   ├── paymentlinks/           # Payment link CRUD + activation
│   └── webhooks/               # Busha webhook receiver + signature verification
└── web/
    ├── embed.go                # go:embed directive (exports Templates FS)
    └── templates/              # Go html/template files
        ├── base.html           # Shared layout (sidebar, mobile nav, overlay)
        ├── styles.html         # Inlined CSS with responsive breakpoints
        ├── shop.html           # Product catalog + cart + checkout
        ├── wallet.html         # Balances + deposit addresses + VBAN
        ├── payouts.html        # Bank transfer form
        ├── payment_links.html  # Create/list/activate payment links
        └── orders.html         # Order list with status tracking
```

### How It Works

1. `web/embed.go` uses `//go:embed templates` to bundle all template files
2. `internal/server/web.go` imports the embedded FS and registers page handlers
3. Each page composes: `base.html` (layout) + `styles.html` (CSS) + `{page}.html` (content + JS)
4. The shop page injects the catalog as `template.JS` so it renders client-side without an extra fetch
5. All other pages fetch data from `/api/*` endpoints using the same Busha client

**Run**: `go run ./cmd/server/main.go` — serves on `:8080`, everything compiled in.

---

## 1. Payment Request Flow (Hosted Checkout)

The primary flow for accepting payments. Customer shops, checks out, and is redirected to Busha's hosted checkout.

```mermaid
sequenceDiagram
    participant Browser
    participant Snackbox
    participant Busha API
    participant Busha Checkout

    Browser->>Snackbox: GET / (shop page, rendered via template)
    Snackbox-->>Browser: HTML with catalog data embedded

    Browser->>Browser: User adds items to cart (localStorage)
    Browser->>Snackbox: POST /api/orders/<br/>{items, customer_email}

    Snackbox->>Snackbox: Validate cart + resolve prices from catalog
    Snackbox->>Busha API: POST /v1/payments/requests<br/>{source_currency: NGN, target_currency: NGN,<br/>source_amount, additional_info}

    alt Success
        Busha API-->>Snackbox: {id, checkout_url, status: "pending"}
        Snackbox->>Snackbox: Store order (in-memory) with payment_request_id
        Snackbox-->>Browser: 201 {order_id, checkout_url}
        Browser->>Browser: window.open(checkout_url) in new tab
        Browser->>Snackbox: Navigate to /orders page

        Browser->>Busha Checkout: Customer completes payment
        Busha Checkout-->>Browser: Redirects back (or tab closed)

        Browser->>Snackbox: GET /api/orders/{id}
        Snackbox->>Busha API: GET /v1/payments/requests/{payment_request_id}
        Busha API-->>Snackbox: {status: "paid"|"failed"|"expired"}
        Snackbox->>Snackbox: Update order status
        Snackbox-->>Browser: Order with current status
    else Error
        Busha API-->>Snackbox: {error: {name, message}}
        Snackbox-->>Browser: 502 {error: message}
    end
```

### Implementation

**Order creation** (`internal/orders/service/service.go`):
```go
func (s *Service) Create(ctx context.Context, lines []CartLine, email string) (*types.Order, error) {
    // Validate inputs
    if len(lines) == 0 { return nil, ErrEmptyCart }
    if !emailRe.MatchString(email) { return nil, ErrInvalidEmail }

    // Build order from catalog prices
    order := &types.Order{ID: newID(), Currency: "NGN", Status: types.StatusPending}
    for _, l := range lines {
        it, _ := s.catalog.Get(l.ItemID)
        order.Items = append(order.Items, types.LineItem{...})
        order.Total += it.Price * int64(l.Quantity)
    }

    // Create Busha payment request
    pr, err := s.busha.PaymentRequests.Create(ctx, busha.PaymentRequestInput{
        SourceCurrency: "NGN",
        TargetCurrency: "NGN",
        SourceAmount:   strconv.FormatInt(order.Total, 10),
        AdditionalInfo: map[string]string{"email": email, "source": "snackbox-web"},
    })

    order.PaymentRequestID = pr.ID
    order.CheckoutURL = pr.CheckoutURL
    s.repo.SaveOrder(order)
    return order, nil
}
```

**Status polling** (`GET /api/orders/{id}` refreshes from Busha if still pending):
```go
func (s *Service) Get(ctx context.Context, id string) (*types.Order, error) {
    o, _ := s.repo.FindOrder(id)
    if o.Status == types.StatusPending && time.Since(o.CreatedAt) < 30*time.Minute {
        pr, err := s.busha.PaymentRequests.Get(ctx, o.PaymentRequestID)
        if err == nil {
            applyBushaStatus(o, pr.Status) // maps paid/completed/success → paid, etc.
            s.repo.SaveOrder(o)
        }
    }
    return o, nil
}
```

**Order listing** (`GET /api/orders/`):
```go
func (s *Service) List() []*types.Order {
    return s.repo.ListOrders()
}
```

### Frontend Behavior
- Cart persisted in `localStorage`
- On checkout: POST order → open Busha checkout in new tab → redirect to /orders
- Orders page fetches the full list and renders a table with status badges + "Pay" button for pending orders

---

## 2. Wallet Balance Flow

Aggregates balances, crypto deposit addresses, and virtual bank accounts into a single snapshot.

```mermaid
sequenceDiagram
    participant Browser
    participant Snackbox
    participant Busha API

    Browser->>Snackbox: GET /wallet (template rendered)
    Browser->>Snackbox: GET /api/wallet/
    Snackbox->>Busha API: GET /v1/balances
    Busha API-->>Snackbox: [{currency, available: {amount}}]

    loop For each crypto: BTC, USDT, USDC, ETH
        Snackbox->>Busha API: GET /v1/addresses/{currency}
        alt Has address
            Busha API-->>Snackbox: {address}
        else No address / error
            Note over Snackbox: Skip (soft fail)
        end
    end

    Snackbox->>Busha API: GET /v1/virtual_bank_accounts/NGN
    alt BVN verified
        Busha API-->>Snackbox: {bank_name, account_number, account_name}
    else Not verified
        Note over Snackbox: Skip VBAN section
    end

    Snackbox-->>Browser: {balances, depositAddresses, virtualAccount}
    Browser->>Browser: Render balance cards + address table + VBAN
```

### Implementation (`internal/wallet/service/service.go`)

**Soft-fail aggregation** — balances are required, everything else degrades gracefully:
```go
func (s *Service) Snapshot(ctx context.Context) (*types.Snapshot, error) {
    bals, err := s.b.Balances.List(ctx)
    if err != nil { return nil, err } // Only hard failure

    snap := &types.Snapshot{DepositAddresses: map[string]string{}}
    for _, b := range *bals {
        snap.Balances = append(snap.Balances, types.BalanceLine{
            Currency: b.Currency, Amount: b.Available.Amount,
        })
    }

    // Soft-fail: crypto addresses
    for _, code := range []string{"BTC", "USDT", "USDC", "ETH"} {
        if addr, err := s.b.Addresses.Get(ctx, code); err == nil && addr != nil {
            snap.DepositAddresses[code] = addr.Address
        }
    }

    // Soft-fail: VBAN
    if vban, err := s.b.VBAN.Get(ctx, "NGN"); err == nil && vban != nil {
        snap.VirtualAccount = &types.VirtualAccount{...}
    }

    return snap, nil
}
```

**Address regeneration** (`POST /api/wallet/addresses/{currency}/regenerate`):
```go
func (s *Service) RegenerateAddress(ctx context.Context, currency string) (*busha.DepositAddress, error) {
    return s.b.Addresses.Regenerate(ctx, busha.RegenerateAddressInput{
        Currency: currency, Network: currency,
    })
}
```

### Key Pattern: Balance Structure
The Busha API returns nested balance objects — `available` is an object with `amount`, not a flat string:
```go
type Balance struct {
    Currency  string         `json:"currency"`
    Available *BalanceAmount `json:"available,omitempty"`
}
type BalanceAmount struct {
    Amount   string `json:"amount"`
    Currency string `json:"currency"`
}
```

---

## 3. Bank Transfer (Payout) Flow

Four-step flow: resolve account → create recipient → create quote → execute transfer.

```mermaid
sequenceDiagram
    participant Browser
    participant Snackbox
    participant Busha API

    Browser->>Snackbox: GET /payouts (template rendered)
    Browser->>Snackbox: GET /api/payouts/banks
    Snackbox->>Busha API: GET /v1/banks?country=NG&currency=NGN
    Busha API-->>Snackbox: [{code, name}]
    Snackbox-->>Browser: Bank list (cached 1hr)

    Browser->>Browser: User selects bank + enters 10-digit account
    Browser->>Snackbox: POST /api/payouts/resolve<br/>{bankCode, accountNumber}
    Snackbox->>Busha API: POST /v1/recipients/resolve-bank-account<br/>{country_id: NG, currency_id: NGN,<br/>channel: bank_transfer, bank_code, account_number}
    Busha API-->>Snackbox: {account_name}
    Snackbox-->>Browser: {accountName: "JOHN DOE"}

    Browser->>Browser: Display resolved name, user enters amount
    Browser->>Snackbox: POST /api/payouts/recipients<br/>{bankCode, bankName, accountNumber, accountName}
    Snackbox->>Busha API: POST /v1/recipients<br/>{type: ngn_bank, currency: NGN, country_code: NG, ...}
    Busha API-->>Snackbox: {id: recipient_id}

    Browser->>Snackbox: POST /api/payouts/<br/>{recipientId, amount}
    Snackbox->>Busha API: POST /v1/quotes<br/>{source_currency: NGN, target_currency: NGN,<br/>source_amount, pay_out: {type: bank_transfer, recipient_id}}
    Busha API-->>Snackbox: {id: quote_id}

    Snackbox->>Busha API: POST /v1/transfers<br/>{quote_id}
    Busha API-->>Snackbox: {id: transfer_id, status: "processing"}
    Snackbox-->>Browser: {transferId, status, quoteId}
```

### Implementation (`internal/payouts/service/service.go`)

**Bank list with caching**:
```go
func (s *Service) Banks(ctx context.Context) ([]types.BankSummary, error) {
    s.banksMu.Lock()
    defer s.banksMu.Unlock()
    if len(s.banksCache) > 0 && time.Since(s.banksFetched) < time.Hour {
        return s.banksCache, nil
    }
    bs, _ := s.b.Banks.List(ctx, busha.ListBanksOptions{Country: "NG", Currency: "NGN"})
    // ... convert and cache
}
```

**Quote + Transfer as atomic operation**:
```go
func (s *Service) Payout(ctx context.Context, in types.PayoutRequest) (*types.PayoutResponse, error) {
    q, err := s.b.Quotes.Create(ctx, busha.QuoteInput{
        SourceCurrency: "NGN",
        TargetCurrency: "NGN",
        SourceAmount:   in.Amount,
        PayOut: &busha.PayOut{Type: busha.PayOutTypeBankTransfer, RecipientID: in.RecipientID},
    })
    if err != nil { return nil, err }

    t, err := s.b.Transfers.Create(ctx, busha.TransferInput{QuoteID: q.ID})
    if err != nil { return nil, err }

    return &types.PayoutResponse{TransferID: t.ID, Status: string(t.Status), QuoteID: q.ID}, nil
}
```

### Frontend Flow
- Bank dropdown populated from `/api/payouts/banks`
- Account resolution triggered automatically when bank + 10-digit number entered
- Resolved name shown as a green badge for confirmation
- Single "Send Payout" button creates recipient → quotes → transfers in sequence

---

## 4. Payment Link Flow

Create reusable/one-time payment links, activate them, and share the URL.

```mermaid
sequenceDiagram
    participant Browser
    participant Snackbox
    participant Busha API

    Browser->>Snackbox: GET /payment-links (template rendered)
    Browser->>Snackbox: GET /api/payment-links/
    Snackbox->>Busha API: GET /v1/payments/links?limit=20&sort=desc
    Busha API-->>Snackbox: [{id, name, status, url, target_amount}]
    Snackbox-->>Browser: Payment links list

    Note over Browser: User clicks "+ New Link"
    Browser->>Snackbox: POST /api/payment-links/<br/>{name, title, description, amount, currency, oneTime, requireEmail}
    Snackbox->>Busha API: POST /v1/payments/links<br/>{name, title, target_currency, target_amount,<br/>fixed, one_time, require_extra_info}
    Busha API-->>Snackbox: {id, url, status: "inactive"}
    Snackbox-->>Browser: {id, url, status}

    Note over Browser: User clicks "Activate"
    Browser->>Snackbox: POST /api/payment-links/{id}/activate
    Snackbox->>Busha API: POST /v1/payments/links/{id}/activate
    Busha API-->>Snackbox: {status: "active"}
    Snackbox-->>Browser: Updated link
```

### Implementation (`internal/paymentlinks/service/service.go`)

**Create with extra_info handling**:
```go
func (s *Service) Create(ctx context.Context, in types.CreateRequest) (*types.CreateResponse, error) {
    var extra []busha.ExtraInfoField
    if in.RequireEmail {
        extra = []busha.ExtraInfoField{{FieldName: "email", Required: true}}
    }
    pl, err := s.b.PaymentLinks.Create(ctx, busha.PaymentLinkInput{
        Fixed:            in.Amount != "",
        OneTime:          in.OneTime,
        Name:             in.Name,
        Title:            in.Title,
        Description:      in.Description,
        TargetCurrency:   in.Currency,
        TargetAmount:     in.Amount,
        RequireExtraInfo: extra,
    })
    return &types.CreateResponse{ID: pl.ID, URL: pl.URL, Status: string(pl.Status)}, err
}
```

### Key Detail: `require_extra_info` Format
The API expects an array of `{field_name, required}` objects — not a flat boolean or map:
```json
"require_extra_info": [{"field_name": "email", "required": true}]
```

---

## 5. Frontend Architecture

### Template Composition

Each page is three templates composed at render time:

```go
func newTemplates(page string) *template.Template {
    return template.Must(template.ParseFS(web.Templates,
        "templates/base.html",    // shared layout
        "templates/styles.html",  // CSS
        "templates/"+page+".html", // page content + scripts
    ))
}
```

Page templates define blocks that override the base:
```html
{{define "title"}}Snackbox — Shop{{end}}
{{define "heading"}}Shop{{end}}
{{define "content"}}...{{end}}
{{define "scripts"}}...{{end}}
```

### Responsive Design

Two breakpoints handle desktop → tablet → mobile:

| Breakpoint | Behavior |
|-----------|----------|
| > 768px | Full sidebar visible, content offset 220px |
| ≤ 768px | Sidebar hidden off-screen, top bar with hamburger appears, grids collapse to 1 column |
| ≤ 480px | Tighter padding, 2-column product grid, smaller product images |

Mobile navigation: hamburger button toggles `.sidebar.open` (translateX) + `.overlay.show` (backdrop). Clicking the overlay closes the nav.

### Data Strategy

| Page | Data Loading |
|------|-------------|
| Shop | Catalog JSON injected server-side via `template.JS` — zero-latency render |
| Wallet | Client-side fetch to `/api/wallet/` on page load |
| Payouts | Banks fetched on load, resolution triggered on input |
| Payment Links | List fetched on load, CRUD via modal |
| Orders | List fetched on load, status badges reflect Busha state |

---

## 6. Authentication

All requests use two headers:

```go
req.Header.Set("Authorization", "Bearer "+c.secretKey)
if c.needsPublicKey(path) {
    req.Header.Set("X-BU-PUBLIC-KEY", c.publicKey)
}
```

The public key is only required for specific endpoints:
- `/v1/payments/requests` (payment request creation/retrieval)
- `/v1/merchants` (merchant info)

### Environment Configuration

```env
BUSHA_SECRET_KEY=sk_sandbox_xxx        # Bearer token for all API calls
BUSHA_PUBLIC_KEY=pub_xxx               # Required for payment endpoints
BUSHA_BASE_URL=https://api.sandbox.busha.so
BUSHA_WEBHOOK_SECRET=whsec_xxx         # HMAC secret for webhook signature verification
PORT=8080
```

---

## 7. Error Handling

### Unified Pattern

All handlers use the same error-handling approach:

```go
func writeErr(w http.ResponseWriter, err error) {
    var ae *busha.APIError
    if errors.As(err, &ae) {
        writeJSON(w, http.StatusBadGateway, map[string]string{"error": ae.Message})
        return
    }
    writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
}
```

The Busha client extracts structured errors from the API response envelope:
```go
type APIError struct {
    Name       string `json:"name"`
    Message    string `json:"message"`
    StatusCode int
    RequestID  string
}
```

### Frontend Error Display

All API errors render as inline alerts below the triggering action — no popups, no page redirects:
```html
<div class="alert alert-error">Account resolution failed</div>
```

---

## 8. Webhook Integration (Implemented)

Snackbox now receives real-time payment status updates via `POST /webhooks/busha`.

```mermaid
sequenceDiagram
    participant Busha API
    participant Snackbox /webhooks/busha
    participant Store

    Note over Snackbox /webhooks/busha: One-time setup
    Snackbox /webhooks/busha->>Busha API: POST /v1/webhooks<br/>{url: "https://your-domain/webhooks/busha",<br/>events: ["payment_request.*", "transfer.*"]}
    Busha API-->>Snackbox /webhooks/busha: {id, secret}
    Note over Snackbox /webhooks/busha: Save secret as BUSHA_WEBHOOK_SECRET

    Note over Busha API: Customer pays
    Busha API->>Snackbox /webhooks/busha: POST /webhooks/busha<br/>X-Busha-Signature: hmac_sha256(secret, body)<br/>{event: "payment_request.paid", data: {id, status}}

    Snackbox /webhooks/busha->>Snackbox /webhooks/busha: Verify HMAC-SHA256 signature
    Snackbox /webhooks/busha->>Store: Lookup order by payment_request_id
    Snackbox /webhooks/busha->>Store: Update order status → "paid"
    Snackbox /webhooks/busha-->>Busha API: 200 OK
```

### Implementation (`internal/webhooks/service/service.go`)

**Signature verification:**
```go
func (s *Service) VerifySignature(body []byte, signature string) bool {
    if s.webhookSecret == "" {
        return true // skip in dev if no secret configured
    }
    mac := hmac.New(sha256.New, []byte(s.webhookSecret))
    mac.Write(body)
    expected := hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(expected), []byte(signature))
}
```

**Event dispatch:**
```go
func (s *Service) ProcessEvent(event string, data json.RawMessage) error {
    switch event {
    case "payment_request.paid", "payment_request.failed", "payment_request.expired":
        // Unmarshal {id, status}, lookup order by PaymentRequestID, apply status
    case "transfer.completed", "transfer.failed":
        // Log transfer event (no order linkage in current schema)
    }
}
```

### Handled Events
| Event | Action |
|-------|--------|
| `payment_request.paid` | Mark order as paid |
| `payment_request.failed` | Mark order as failed |
| `payment_request.expired` | Mark order as expired |
| `payment_request.completed` | Mark order as paid |
| `payment_request.cancelled` | Mark order as failed |
| `transfer.completed` | Log (no order linkage) |
| `transfer.failed` | Log (no order linkage) |

### Key Design Decisions
- Always returns `200 OK` to Busha — even on processing errors — to prevent retries
- Invalid signatures are logged as warnings but still return 200 (no info leak)
- If `BUSHA_WEBHOOK_SECRET` is empty, signature verification is skipped (dev mode)
- Order lookup uses `GetOrderByPaymentRequestID` on the store
- Status is only updated if it actually changed (prevents redundant writes)

---

## 8b. Production Hardening (Implemented)

### Rate Limiting
Token bucket per IP (10 req/s sustained, 20 burst). Returns `429 {"error":"rate limit exceeded"}`.

### Idempotency
`POST /api/orders` accepts an `Idempotency-Key` header. If the same key is sent within 24 hours, the cached response is replayed (indicated by `X-Idempotent-Replayed: true` header).

### Request Body Limit
All endpoints reject bodies larger than 1 MB.

### Input Validation
| Check | Limit | Error |
|-------|-------|-------|
| Items per order | max 20 | "maximum 20 items per order" |
| Quantity per item | max 100 | "quantity must be between 1 and 100" |
| Email format | regex | "invalid email" |
| Empty cart | min 1 item | "cart is empty" |

---

## 9. Running the Application

```bash
cd snackbox

# Set up environment
cp .env.example .env
# Edit .env with your Busha sandbox credentials

# Run (templates compiled into binary)
go run ./cmd/server/main.go

# Or build a standalone binary
go build -o snackbox ./cmd/server/
./snackbox
```

Open `http://localhost:8080` — the entire app (HTML, CSS, JS) is served from the single binary.

---

## 10. API Endpoint Summary

| Snackbox Route | Method | Busha API | Purpose |
|---------------|--------|-----------|---------|
| `/api/catalog/` | GET | — | List products (in-memory) |
| `/api/orders/` | GET | — | List all orders |
| `/api/orders/` | POST | `POST /v1/payments/requests` | Create order + payment request |
| `/api/orders/{id}` | GET | `GET /v1/payments/requests/{id}` | Get order (refreshes status) |
| `/api/wallet/` | GET | `GET /v1/balances` + addresses + VBAN | Wallet snapshot |
| `/api/wallet/addresses/{cur}/regenerate` | POST | `POST /v1/addresses/regenerate` | New deposit address |
| `/api/payouts/banks` | GET | `GET /v1/banks` | List Nigerian banks |
| `/api/payouts/resolve` | POST | `POST /v1/recipients/resolve-bank-account` | Verify bank account |
| `/api/payouts/recipients` | POST | `POST /v1/recipients` | Create transfer recipient |
| `/api/payouts/` | POST | `POST /v1/quotes` + `POST /v1/transfers` | Execute payout |
| `/api/payouts/{id}` | GET | `GET /v1/transfers/{id}` | Check transfer status |
| `/api/payment-links/` | GET | `GET /v1/payments/links` | List payment links |
| `/api/payment-links/` | POST | `POST /v1/payments/links` | Create payment link |
| `/api/payment-links/{id}` | GET | `GET /v1/payments/links/{id}` | Get link details |
| `/api/payment-links/{id}/activate` | POST | `POST /v1/payments/links/{id}/activate` | Activate link |
| `/webhooks/busha` | POST | — (receives from Busha) | Webhook receiver for payment events |
