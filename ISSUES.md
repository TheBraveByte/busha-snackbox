# Busha API — Known Issues & Documentation Errors

Last verified: 2026-06-29  
Docs reference: https://docs.busha.io/api-reference/paymentrequests/create-a-payment-request

---

## Documentation Errors

### 1. `Authorization: Bearer` marked as working — actually rejected

**What the docs say:** `Authorization: Bearer <base64(apiKey:secretKey)>` is the auth method, marked as optional.

**What actually happens:** The payment requests endpoint returns `{"error":{"name":"unauthorized","message":"Unauthorized request"}}` whenever a Bearer token is present — even though the same token works on all other endpoints.

| Auth method | Result |
|-------------|--------|
| `Authorization: Bearer <token>` only | 401 Unauthorized |
| `Authorization: Bearer <token>` + `X-BU-PUBLIC-KEY` | 401 Unauthorized |
| `X-BU-PUBLIC-KEY` only | **200 Success** |

**Conclusion:** For payment requests, `X-BU-PUBLIC-KEY` is the **only** valid auth — not optional as the docs state. Bearer must NOT be sent.

---

### 2. `pay_in` field marked as "Optional" — actually required

**What the docs say:** `pay_in` is an optional object with fields: `type`, `network`, `phone`, `recipient_id`.

**What actually happens:** Without `pay_in`, the API returns `{"error":{"name":"bad_request","message":"Deposit method is required"}}`.

**Valid `pay_in.type` enum values (from docs):**
- `"temporary_bank_account"` — generates a temp bank account for fiat deposit
- `"balance"` — pay from existing Busha balance
- `"address"` — pay via crypto (requires `network` field: BTC, TRX, ERC20, BEP20, etc.)
- `"mobile_money"` — mobile money payment
- `"direct_debit"` — direct debit (requires `recipient_id`)

**Conclusion:** `pay_in` is required, not optional. At minimum `{"type": "temporary_bank_account"}` must be provided for NGN fiat payments.

---

### 3. `X-BU-PUBLIC-KEY` labelled "Optional" — actually the only auth method

**What the docs say:** `X-BU-PUBLIC-KEY` is listed as an optional header with example `pub_uibaidu930ani`.

**What actually happens:** It is the ONLY authentication that works for this endpoint. Bearer token causes a 401. Sending both also fails.

**Conclusion:** The docs should mark `X-BU-PUBLIC-KEY` as **required** and explicitly state that Bearer token must not be sent for payment request endpoints.

---

### 4. No `checkout_url` in response

The docs response schema shows no `checkout_url` field. For `temporary_bank_account` payments, the customer pays by transferring to the bank details Busha generates. The payment request ID can be polled via `GET /v1/payments/requests/{id}` to track status.

Previous internal notes assumed a hosted checkout redirect URL would be returned — this is not the case.

---

### 5. `additional_info.email` is the only truly required field in the body

Despite `source_currency` and `target_currency` being marked as required, the error hierarchy shows:
1. Missing `pay_in` → "Deposit method is required" (even with currencies present)
2. Missing currencies → `request_validation` error listing them
3. Missing `additional_info.email` → validation error

The actual required fields in order of validation priority:
1. `pay_in` (object with `type`)
2. `source_currency`
3. `target_currency`
4. `additional_info.email`

---

## Failing Request (401 Unauthorized)

```bash
curl -X POST https://api.sandbox.busha.so/v1/payments/requests \
  -H "Authorization: Bearer HdWbDBsaUVBODpBWmhuQklURFYxQXpGVHZuUjZZejVkbjNFc0RYcVBySDJGaDFOTjdGWnZBcmRoR0E=" \
  -H "Content-Type: application/json" \
  -d '{
    "source_currency": "NGN",
    "target_currency": "NGN",
    "source_amount": "2500",
    "pay_in": {
      "type": "temporary_bank_account"
    },
    "additional_info": {
      "email": "customer@example.com",
      "name": "Order name",
      "source": "web"
    }
  }'
```

**Response:**
```json
{"error":{"name":"unauthorized","message":"Unauthorized request"}}
```

Adding `X-BU-PUBLIC-KEY` alongside the Bearer token does NOT fix it — the Bearer token itself triggers the rejection.

---

## Correct Working Request (200 Success)

```bash
curl -X POST https://api.sandbox.busha.so/v1/payments/requests \
  -H "X-BU-PUBLIC-KEY: pub_gg16MaBdPQzwq8a0m8JiT" \
  -H "Content-Type: application/json" \
  -d '{
    "source_currency": "NGN",
    "target_currency": "NGN",
    "source_amount": "2500",
    "pay_in": {
      "type": "temporary_bank_account"
    },
    "additional_info": {
      "email": "customer@example.com",
      "name": "Order name",
      "source": "web"
    }
  }'
```

**Do NOT include `Authorization: Bearer` header — it will cause a 401.**

---

## Sandbox Issues (not documentation errors)

### 6. Recipient Creation — "Must be 10 digits"

**Endpoint:** `POST /v1/recipients`

**Behaviour:** Returns validation error "Must be 10 digits" even when a valid 10-digit Nigerian bank account number is provided.

**Impact:** Payout flow (creating transfer recipients) is blocked in sandbox.

---

### 7. Payment Links — Generic validation errors

**Endpoint:** `POST /v1/payments/links`

**Behaviour:** Returns generic `request_validation` errors without clear indication of what field is invalid.

**Impact:** Payment link creation is unreliable.

---

## Summary

| Feature | Status | Issue |
|---------|--------|-------|
| Wallet / Balances | Working | — |
| Banks list | Working | — |
| Bank account resolve | Working | — |
| Payment Requests (checkout) | **Working** | Fixed — docs errors #1, #2, #3 |
| Webhooks (real-time updates) | **Implemented** | Signature verification + event dispatch |
| Rate Limiting | **Implemented** | 10 req/s per IP, burst 20 |
| Idempotency | **Implemented** | POST /api/orders with Idempotency-Key header |
| Recipients (payouts) | Blocked | Sandbox issue #6 |
| Payment Links | Blocked | Sandbox issue #7 |

---

## Key Takeaways

1. **Do NOT send Bearer token to `/v1/payments/requests`** — use `X-BU-PUBLIC-KEY` only
2. **`pay_in` is required** despite docs saying optional — specify `{"type": "temporary_bank_account"}` for fiat
3. **The docs mark critical fields as "Optional"** when they are actually required for the endpoint to work
4. **No hosted checkout URL** — customer pays via bank transfer; poll the payment request status for updates
