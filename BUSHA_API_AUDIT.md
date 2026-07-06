# Busha API — Live Audit & Feature Roadmap

**Tested:** 2026-07-06 against `https://api.sandbox.busha.so`
**How:** real sandbox keys, live `curl` calls, actual responses recorded.
**Merchant under test:** username `yusuf`, supported currencies `USDT, ETH, USDC, BTC`, holds `NGN` and `GHS` fiat balances.

This is meant to be read top-to-bottom like notes from a colleague who just
spent an afternoon poking every endpoint. It has three parts:

1. What works and what doesn't (the honest status table).
2. The gotchas that will waste your time if nobody warns you.
3. What we can actually *build on Snack Box* with the endpoints that work.

---

## 1. Status at a glance

| Area | Endpoint | Result | Notes |
|------|----------|--------|-------|
| Merchant | `GET /v1/merchants` | ✅ 200 | Returns username + supported currencies. Our identity anchor. |
| Balances | `GET /v1/balances` | ✅ 200 | Nested `{amount, currency, fiat}` objects — not plain strings. |
| Balances | `GET /v2/balances` | ❌ 404 | **v2 does not exist in sandbox.** Use v1. |
| Currencies | `GET /v1/currencies` | ✅ 200 | Full crypto + fiat catalog with networks. |
| Currencies | `GET /v2/currencies` | ❌ 404 | **v2 does not exist.** The `.http` samples that use v2 are wrong. |
| Countries | `GET /v1/countries` | ✅ 200 | — |
| Banks | `GET /v1/banks?country=NG&currency=NGN` | ✅ 200 | Full NG bank list with codes. |
| Pairs (FX) | `GET /v1/pairs?base=BTC&counter=NGN` | ✅ 200 | Live buy/sell prices + min amounts. Powers Exchange. |
| Transactions | `GET /v1/transactions` | ✅ 200 | Unified ledger: deposits, transfers, etc. |
| Transfers | `GET /v1/transfers` | ✅ 200 | Movement history with stages/fees/rate. |
| Recipients | `GET /v1/recipients` | ✅ 200 | Lists saved payout recipients. |
| Recipients | `POST /v1/recipients/resolve-bank-account` | ✅ 201 | Resolves account name from bank code + number. |
| Recipients | `POST /v1/recipients` | ✅ 201 | Creates a payout recipient (10-digit NGN account works fine). |
| Recipients | `POST /v2/recipients*` | ❌ 404 | **v2 does not exist.** Our client already uses v1 — good. |
| Quotes | `GET /v1/quotes`, `GET /v1/quotes/{id}` | ✅ 200 | Quote history + lookup. |
| Quotes | `GET /v1/quote/payment_options` | ✅ 200 | Deposit/withdraw channels with min/max/fees. |
| Quotes | `POST /v1/quotes/unauthenticated` | ✅ 201 | **Public price discovery — works, no self-transfer trap.** |
| Quotes | `POST /v1/quotes` (authenticated) | ⚠️ 400 | `self_transfer` unless source ≠ destination profile. See §2. |
| Payment requests | `GET/POST /v1/payments/requests` | ✅ 200/201 | Our checkout flow. Already live. |
| Payment links | `GET /v1/payments/links` | ✅ 200 | Empty list; creation is finicky (see §2). |
| Crypto addresses | `GET /v1/addresses/{currency}` | ✅ 200 | Returns deposit address + QR. Powers "Receive crypto". |
| VBAN | `GET /v1/virtual_bank_accounts/{ccy}/terms` | ✅ 200 | Terms/limits always available. |
| VBAN | `GET /v1/virtual_bank_accounts/{ccy}` | ⚠️ 400 | `err_bvn_verification_required` — needs BVN first. Not a bug. |
| Customers | `GET /v1/customers` | ✅ 200 | Full customer records. |
| Customers | `GET /v2/customers`, `/v2/customers/industries` | ❌ 404 | **v2 does not exist.** Use v1. |
| Validate | `POST /v1/validate` | ⚠️ 400 | Needs exact schema (`type: "address"`) — easy to get wrong. |
| Pay lookup | `GET /v1/pay/{username}` | ⚠️ 404 | `Profile not found` for the merchant's own username in sandbox. |

Legend: ✅ works · ⚠️ works but with a catch · ❌ doesn't exist / blocked.

---

## 2. The gotchas (read this before you burn an afternoon)

### 2.1 There is no `v2` in this sandbox — full stop
`v2/balances`, `v2/currencies`, `v2/customers`, `v2/recipients` all return
`{"message":"endpoint not found"}`. Busha's public docs and several of the
`.http` sample files reference `v2`, but the running sandbox only serves `v1`.

**Good news:** our Go client (`internal/busha/*`) already hardcodes `v1`
everywhere, so Snack Box is on the correct paths. If you copy a request
straight out of the docs and it 404s, drop it to `v1` before assuming your
code is broken.

### 2.2 Authenticated quotes reject "self transfer" — and that's correct
`POST /v1/quotes` returns `{"name":"self_transfer","message":"Self transfer
is not allowed"}` for basically every pair we tried at the merchant level.

This is **not** an API bug. The sandbox test recipient (account `0123456789`)
resolves to account name **`yusuf`** — which is the merchant's *own* account.
So Busha correctly refuses to let you quote a transfer from yourself to
yourself. For a real conversion/payout you need a genuinely third-party
destination (a different recipient, or an on-behalf-of customer via
`X-BU-PROFILE-ID`).

**Practical rule for building Exchange:**
- For *showing a rate to the user*, call `POST /v1/quotes/unauthenticated`
  (public price discovery). It works cleanly (`201`) and needs no recipient.
- For *executing* a conversion/payout, attach a `pay_out` pointing at a real
  third-party `recipient_id`, or quote on behalf of a customer.

### 2.3 VBAN needs BVN before it hands you an account number
`GET /v1/virtual_bank_accounts/NGN` → `400 err_bvn_verification_required`.
The `/terms` sub-resource works without BVN, so the UX is: show terms → collect
BVN → then fetch the account. Treat the 400 as "not onboarded yet", not "down".

### 2.4 Payment requests: public key only, no Bearer
Confirmed still true (matches the older `ISSUES.md`): `POST /v1/payments/requests`
wants **only** `X-BU-PUBLIC-KEY`. Send a `Bearer` token and you get `401`.
Everywhere *else* wants the Bearer secret key. Our client already special-cases
this — don't "fix" it.

### 2.5 `POST /v1/validate` is schema-strict
It rejected a plausible `{currency, address}` body with
`schema_validation: value must be 'address'`. The endpoint expects a precise
shape (a `type: "address"` discriminator). Low priority, but budget time if you
wire it up.

### 2.6 Payment links creation is unreliable
Listing works and returns `[]`. Creation historically throws generic
`request_validation` errors with no field hint. Treat payment-links creation as
"experimental" until Busha tightens the error messages.

---

## 3. What we can build on Snack Box (feature roadmap)

Snack Box today is "browse snacks → checkout → poll status". Every endpoint
above that works is a feature we're leaving on the table. Ordered by
value-to-effort:

### 3.1 Transactions ledger  ·  `GET /v1/transactions`  ·  ✅ ready
A single "Activity" screen showing every money movement — deposits, checkout
settlements, payouts, swaps — with type, amount, status, and timestamp.
Read-only, low-risk, and it makes the whole app feel like a real product.

### 3.2 Exchange / Swap  ·  `GET /v1/pairs` + `POST /v1/quotes*`  ·  ✅ ready
The flagship. "Convert NGN → USDT" style screen:
1. Pull the live pair price from `/v1/pairs`.
2. Show a real quote via `/v1/quotes/unauthenticated` as the user types.
3. On confirm, create an authenticated quote with a `pay_out` destination and
   fire a transfer. (Respect the self-transfer rule from §2.2.)

### 3.3 Receive money  ·  `GET /v1/addresses/{ccy}` + VBAN  ·  ✅ / ⚠️
Two ways to get paid *into* the balance:
- **Crypto:** show the deposit address + QR from `/v1/addresses/{currency}`.
- **Fiat (NGN):** show VBAN terms, collect BVN, then surface the virtual bank
  account. Gate gracefully on the BVN 400.

### 3.4 Customer sub-accounts  ·  `GET /v1/customers` + `/v1/balances`  ·  ✅
Provision a Busha customer per Snack Box user, then transact *on their behalf*
using `X-BU-PROFILE-ID`. This is what turns "one merchant wallet" into
"every customer has their own wallet they can send from".

### 3.5 Payouts hardening  ·  `/v1/recipients` + `/v1/transfers`  ·  ✅
The resolve → create-recipient → quote → transfer chain works on v1. The old
"must be 10 digits" blocker from `ISSUES.md` did **not** reproduce today — a
clean 10-digit NGN account created a recipient with `201`. Worth re-enabling
and finishing the payout screen.

### 3.6 FX rate widget  ·  `GET /v1/pairs`  ·  ✅
A tiny always-visible "1 BTC = ₦87,049,532" ticker. Cheap, and it advertises
the Exchange feature.

---

## 3b. Shipped in this pass

Built on the working endpoints above and wired into the admin app:

- **Transactions ledger** — `/admin/transactions` (`GET /api/transactions`).
- **Exchange / Swap** — `/admin/exchange` (`GET /api/exchange/rate`,
  `POST /api/exchange/quote`, `POST /api/exchange/execute`).
- **Receive (crypto)** — the Wallet page now shows deposit addresses with QR +
  network, after fixing the address list-vs-object decode bug.
- **Customer sub-accounts** — `/admin/subaccounts` (`GET /api/subaccounts`,
  `GET /api/subaccounts/{id}/balances`) using `X-BU-PROFILE-ID`.

Loopholes fixed along the way (the client was decoding several live objects as
plain strings): quote `rate`/`fees`, pair `buy_price`/`sell_price`, balance
`fiat`, transaction `description`/`is_credit`, and the deposit-address `qr_data`
field + array response.

---

## 4. One-line takeaways

1. **Only `v1` exists in sandbox** — ignore every `v2` path in the docs.
2. **`self_transfer` on quotes is correct** — you were quoting yourself; use
   unauthenticated quotes for rates and a real recipient for execution.
3. **Payment requests = public key only**; everything else = Bearer secret key.
4. **VBAN needs BVN**; the 400 is an onboarding gate, not an outage.
5. **The Go client is already on the right (v1) paths** — most "doc bugs" are
   the docs being ahead of the sandbox, not our code being wrong.
