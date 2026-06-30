# Busha API — Developer Q&A

---

## 1. Blockchain hash in the webhook payload

**Q:** In the `transfer.*` samples, `blockchain_hash` is present in `pay_in` (off-ramp). Is `pay_out.blockchain_hash` + `blockchain_url` received on the on-ramp (crypto sent to the user's address) — and in which specific event?

**A:** Yes. Both `blockchain_hash` and `blockchain_url` are present in the webhook payload inside the `pay_in` or `pay_out` object depending on direction:

- **On-ramp (crypto deposit into system):** `pay_in.blockchain_hash` and `pay_in.blockchain_url` appear starting from `transfer.funds_received` and persist through `transfer.funds_converted` and `transfer.completed`.
- **Off-ramp (crypto sent out to user's address):** `pay_out.blockchain_hash` and `pay_out.blockchain_url` appear in `transfer.outgoing_payment_sent` and `transfer.funds_delivered`.

The `transfer.funds_delivered` event is the terminal confirmation — that's where you get the final on-chain hash for payouts. For deposits, `transfer.funds_received` is the first event that carries the hash.

Additional fields available: `from_address`, `network`, `address`, `memo`.

---

## 2. Merchant TX ID / Custom reference passthrough

**Q:** Is there a way to pass a custom string (up to 256 chars) to a widget and retrieve it via webhooks? Required for analytics.

**A:** Yes, via the `reference` field on quotes.

- `POST /v1/quotes` accepts a `reference` field (string, 12–64 characters).
- This reference propagates to the transfer created from that quote.
- The `reference` field appears in webhook payloads for transfer events.

For payment requests, the `additional_info` object accepts arbitrary key-value pairs (e.g., `{"email": "...", "order_id": "..."}`) and these appear in `payment_request.*` webhook events.

**Limitation:** The `reference` field is capped at 64 characters, not 256. If you need longer identifiers, use `additional_info` on payment requests or maintain a server-side mapping keyed by the Busha-assigned `id`.

---

## 3. Headless flow (Customer on backend, Sumsub token-share, on-behalf)

**Q:** Please confirm: create Customer on backend (phone/email) -> token-share with Sumsub -> on-behalf transactions via X-BU-PROFILE-ID, without user logging into Busha. Is there a plan for external_id/merchant_user_id?

**A:** The headless flow is confirmed and works as follows:

1. **Create Customer:** `POST /v1/customers` with `email`, `phone`, `first_name`, `last_name`, `type`, `country_id`, `has_accepted_terms`. Returns a customer `id`.
2. **Share Sumsub token:** `POST /v1/customers/{id}/token-share` with `{"token": "sumsub_applicant_token"}`. This links the KYC verification.
3. **On-behalf transactions:** Include `X-BU-PROFILE-ID: {customer_id}` header on any subsequent API call (quotes, transfers, balances, etc.) to scope operations to that customer.

The user never logs into Busha directly. The business controls the entire flow.

**Regarding external_id/merchant_user_id:** This field does **not exist** in the current `CreateCustomer` schema. The only identifier returned is Busha's own `customer.id`. You must maintain your own mapping (e.g., `your_user_id -> busha_customer_id`) in your database. There's no documented roadmap for adding this field — worth requesting directly from Busha.

---

## 4. On-ramp: single step or two-step?

**Q:** Is it possible to convert NGN to crypto in a single quote using `pay_out.type: address` (on-chain directly to user's address), or is a two-step process required?

**A:** It's a **single logical operation** (quote + transfer), not two separate conversions:

1. Create a crypto recipient: `POST /v1/recipients` with `type: "crypto_address"`, `address: "0x..."`, `network: "ERC20"` (or BTC, TRX, BEP20, etc.)
2. Create a quote: `POST /v1/quotes` with:
   ```json
   {
     "source_currency": "NGN",
     "target_currency": "USDT",
     "source_amount": "50000",
     "pay_out": {
       "type": "address",
       "recipient_id": "rec_xxx"
     }
   }
   ```
3. Execute transfer: `POST /v1/transfers` with `{"quote_id": "quo_xxx"}`

This converts NGN -> crypto and delivers on-chain in one flow. The transfer progresses through: `pending` -> `processing` -> `funds_converted` -> `outgoing_payment_sent` -> `funds_delivered`.

No intermediate "buy to balance then withdraw" step is required. The `pay_out.type: "address"` on the quote handles end-to-end delivery.

---

## 5. Pre-authorisation quote -> transfer (rate locking)

**Q:** Can the `quote_id` from `POST /v1/quotes/unauthenticated` be reused in `POST /v1/transfers`, or is a new quote always required?

**A:** The two endpoints serve different purposes:

- **`POST /v1/quotes/unauthenticated`** — No auth required. Returns a rate estimate with `expires_at`. Intended for displaying indicative pricing before the user commits.
- **`POST /v1/quotes`** — Authenticated. Creates a binding quote that can be executed via `POST /v1/transfers`.

**The unauthenticated quote_id cannot be used in `POST /v1/transfers`.** Transfers require a quote created under an authenticated session (either your business key or via `X-BU-PROFILE-ID`).

**Rate locking behavior:**
- Authenticated quotes lock the rate at creation time.
- The rate is guaranteed until `expires_at` (typically a few minutes).
- If the quote expires before you call `POST /v1/transfers`, you get a "Quote expired" error and must create a fresh one.

**Recommended flow:** Show the unauthenticated quote for UX, then immediately create an authenticated quote and execute the transfer when the user confirms. The rates should be very close if done within seconds.

---

## 6. Webhook retry policies, expected status codes, IP whitelisting

**Q:** What are the retry policies? What status code means success? Static IP list for whitelisting?

**A:** Based on documented behavior:

**Expected response:** Your endpoint must return **HTTP 200 OK**. This signals successful receipt.

**Signature verification:** Webhooks include an `x-bu-signature` header. Verify using HMAC-SHA256:
```
HMAC-SHA256(webhook_secret, raw_request_body) -> base64 encoded
```

**Retry policy:** Not explicitly documented. Defensive best practice: always return 200 immediately (even if processing fails), then handle asynchronously. If you return non-200, assume Busha will retry (but intervals/max attempts are undocumented).

**IP whitelisting:** No static IP list is published for webhook origins (prod or sandbox). You cannot IP-whitelist webhook delivery at this time. Rely on signature verification as the trust mechanism.

**Registration:** Done via the Busha dashboard at Settings > Developer Tools > Webhooks — not via API endpoint. You select events to subscribe to and receive a webhook secret.

---

## 7. Error codes — granular machine-readable taxonomy

**Q:** Is there a granular enum of machine-readable error codes for the API and `error.code` in webhooks?

**A:** The error structure is:

```json
{
  "error": {
    "name": "bad_request",
    "message": "Human readable description"
  }
}
```

**Known `error.name` values:**
- `unauthorized` — Auth failure (401)
- `bad_request` — Invalid input (400)
- `request_validation` — Field-level validation failure (400, includes `fields` array)
- `not_found` — Resource doesn't exist (404)
- `service_unavailable` — Downstream failure (503)

**In webhook failure events** (`transfer.failed`, `payment_request.failed`):
```json
{
  "error": {
    "code": "...",
    "message": "..."
  }
}
```

There is **no published enum of all possible `error.code` values**. The `message` field is freeform text. For programmatic handling, you'll need to match on `name` for API errors and `code` for webhook errors — but a complete taxonomy has not been published. Worth requesting from Busha.

---

## 8. Up-to-date OpenAPI file

**Q:** We've noticed discrepancies between docs and the OpenAPI spec. Can we get a current one?

**A:** Confirmed discrepancies exist between the published docs and actual API behavior:

| Issue | Docs say | Reality |
|-------|----------|---------|
| `pay_in` on payment requests | Optional | **Required** — omitting returns "Deposit method is required" |
| `X-BU-PUBLIC-KEY` on payment requests | Optional | **The only valid auth** — Bearer token causes 401 |
| Balance response | Flat string | **Nested object** `{amount, currency, fiat: {amount, currency}}` |
| `checkout_url` on payment request | Implied | Not always returned — depends on `pay_in.type` |

The docs index is at `https://docs.busha.io/llms.txt` which lists all available pages. No downloadable OpenAPI/Swagger file is publicly hosted. Request the spec directly from your Busha account manager.

---

## 9. SLAs (P50/P99/P90)

**Q:** What are the API SLAs? P50/P99 for read endpoints, P90 for create?

**A:** No public SLA documentation exists. Observed behavior in sandbox:

- Read endpoints (balances, currencies, banks): typically < 500ms
- Write endpoints (create quote, create transfer): typically 1–3s
- Payment request creation: 2–5s (involves downstream bank integration)

These are informal observations, not guarantees. No published uptime commitment (99.9%, etc.) or latency percentiles (P50/P99) are available in the docs. Request formal SLA documentation from Busha for production planning.

---

## 10. Sandbox parity

**Q:** Are currencies/features/auth/webhooks identical to production? Does Sumsub-sharing work in sandbox?

**A:** Sandbox is at `https://api.sandbox.busha.so`. Known differences:

**Working in sandbox:**
- Authentication (Bearer + Public Key flows)
- Balances, Currencies, Banks, Account Resolution
- Quotes (authenticated + unauthenticated)
- Payment Requests (with correct auth — public key only)
- Webhooks (signature verification, event delivery)
- Customer CRUD + token-share endpoint available
- Transfers (creation + status tracking)

**Broken/limited in sandbox:**
- **Recipient creation** (`POST /v1/recipients`) — returns "Must be 10 digits" validation error even with valid Nigerian account numbers
- **Payment Links** — generic validation errors on creation
- **Crypto payouts** — blocked by recipient creation issues
- **Sumsub token-share** — the endpoint exists and accepts the request, but full KYC cycle completion (status -> active) is unverified in sandbox

**Auth difference:** Payment request endpoints (`/v1/payments/requests`) reject Bearer tokens in both environments — use `X-BU-PUBLIC-KEY` only.

**Recommendation:** Assume sandbox has feature gaps. Test critical flows (especially crypto recipients and on-chain delivery) with Busha support assistance, or request a sandbox reset/fix for recipient creation.

---

## Webhook Events Reference

| Event | When | Key payload fields |
|-------|------|-------------------|
| `transfer.pending` | Transfer created | quote_id, amounts, pay_in (address, expires_at, network) |
| `transfer.processing` | Funds being handled | core transfer data |
| `transfer.funds_received` | Deposit confirmed | **blockchain_hash, blockchain_url, from_address** in pay_in |
| `transfer.funds_converted` | Conversion done | pay_in with blockchain verification |
| `transfer.outgoing_payment_sent` | Payout initiated | pay_out details |
| `transfer.funds_delivered` | Payout confirmed | **blockchain_hash, blockchain_url** in pay_out, recipient_details |
| `transfer.funds_not_delivered` | Delivery failed | error object, pay_out |
| `transfer.funds_refunded` | Refund processed | fees, pay_out address |
| `transfer.cancelled` | Cancelled | basic payload |
| `payment_request.pending` | Awaiting payment | pay_in address, rate, additional_info, expires_at |
| `payment_request.processing` | Payment received | **blockchain_hash, blockchain_url** |
| `payment_request.completed` | Success | timeline with steps |
| `payment_request.expired` | Timed out | expires_at |
| `payment_request.failed` | Error | error (code, message) |
| `payment_request.cancelled` | Cancelled | cancellation_reason |
| `customer.verification.active` | KYC approved | status, level |
| `customer.verification.rejected` | KYC denied | rejection_reason |
| `deposit.success` | Fiat/crypto deposited | amount, fee, currency, reference, channel |
| `ramp.transfer.pending` | On/off-ramp started | ramp_type, amounts, rate |
| `ramp.transfer.completed` | Ramp done | completed_at |
| `ramp.transfer.failed` | Ramp error | error (code, message) |
