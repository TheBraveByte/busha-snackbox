# Snackbox

A tiny Lagos snack-ordering shop demonstrating how to integrate the
[Busha](https://busha.so) payments API into a real e-commerce backend.
Browse snacks, add to cart, check out, get redirected to Busha's hosted
checkout, then return to a success page that polls order status.

## Setup

```sh
cp .env.example .env
# edit .env and set BUSHA_SECRET_KEY and BUSHA_PUBLIC_KEY (sandbox keys)
go mod tidy
go run ./cmd/server
```

Then open <http://localhost:8080>.

## Flow

```mermaid
sequenceDiagram
    participant U as Customer
    participant B as Browser
    participant S as Snackbox API
    participant P as Busha API

    U->>B: Open /
    B->>S: GET /api/catalog
    S-->>B: snack items
    U->>B: Add to cart, click Checkout
    B->>S: POST /api/orders {items,email}
    S->>P: POST /v1/payments/requests
    P-->>S: payment_request_id, checkout_url
    S-->>B: {order_id, checkout_url}
    B->>P: redirect to checkout_url
    U->>P: Pay
    P-->>B: redirect to /web/success.html?orderId=...
    loop until terminal status
      B->>S: GET /api/orders/{id}
      S->>P: GET /v1/payments/requests/{id}
      P-->>S: status
      S-->>B: order with refreshed status
    end
```

## What this maps to in the Busha API

| Snackbox route                | Busha endpoint                                  | Purpose                              |
| ----------------------------- | ----------------------------------------------- | ------------------------------------ |
| `POST /api/orders`            | `POST /v1/payments/requests`                    | Create a hosted checkout session     |
| `GET  /api/orders/{id}`       | `GET  /v1/payments/requests/{paymentRequestId}` | Refresh order status from Busha      |

Both Busha calls send `Authorization: Bearer <secretKey>` **and**
`X-BU-PUBLIC-KEY: <publicKey>` — the public key is required despite docs
hinting it is optional; bearer alone returns 401.

## Production Hardening (Implemented)

- **Webhook handler** — `POST /webhooks/busha` receives real-time payment
  status updates from Busha with HMAC-SHA256 signature verification.
  Set `BUSHA_WEBHOOK_SECRET` in `.env`.
- **Rate limiting** — Token bucket per IP (10 req/s sustained, burst 20).
  Returns `429` when exhausted.
- **Idempotency** — `POST /api/orders` accepts an `Idempotency-Key` header.
  Duplicate requests within 24h replay the cached response.
- **Request body limit** — 1 MB max on all endpoints.
- **Input validation** — Max 20 items per order, max 100 quantity per item.

## Still TODO for production

- Retry transient `5xx` from Busha with exponential backoff + jitter.
- Move orders out of JSON file into a real database (Postgres) with a
  unique index on `(payment_request_id)`.
- Add structured request IDs and propagate them to Busha headers for
  cross-system tracing.

## Authentication — Payment Requests

The `/v1/payments/requests` endpoint **only** accepts `X-BU-PUBLIC-KEY` for
authentication. Sending a `Bearer` token causes a 401 — even with a valid
secret key.

**Fails (401):**
```bash
curl -X POST https://api.sandbox.busha.so/v1/payments/requests \
  -H "Authorization: Bearer <secret_key>" \
  -H "Content-Type: application/json" \
  -d '{"source_currency":"NGN","target_currency":"NGN","source_amount":"2500","pay_in":{"type":"temporary_bank_account"},"additional_info":{"email":"test@example.com"}}'
```

**Works (200):**
```bash
curl -X POST https://api.sandbox.busha.so/v1/payments/requests \
  -H "X-BU-PUBLIC-KEY: <public_key>" \
  -H "Content-Type: application/json" \
  -d '{"source_currency":"NGN","target_currency":"NGN","source_amount":"2500","pay_in":{"type":"temporary_bank_account"},"additional_info":{"email":"test@example.com"}}'
```
