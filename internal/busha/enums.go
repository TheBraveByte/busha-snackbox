package busha

type CustomerType string

const (
	CustomerTypeIndividual CustomerType = "individual"
	CustomerTypeBusiness   CustomerType = "business"
)

type CustomerStatus string

const (
	CustomerStatusInactive  CustomerStatus = "inactive"
	CustomerStatusActive    CustomerStatus = "active"
	CustomerStatusInReview  CustomerStatus = "in_review"
	CustomerStatusRejected  CustomerStatus = "rejected"
	CustomerStatusSuspended CustomerStatus = "suspended"
)

type RecipientType string

const (
	RecipientTypeNGNBank       RecipientType = "ngn_bank"
	RecipientTypeCryptoAddress RecipientType = "crypto_address"
)

type PayOutType string

const (
	PayOutTypeBankTransfer  PayOutType = "bank_transfer"
	PayOutTypeCryptoAddress PayOutType = "crypto_address"
)

type TransferChannel string

const (
	TransferChannelBankTransfer TransferChannel = "bank_transfer"
)

type TransferStatus string

const (
	TransferStatusPending        TransferStatus = "pending"
	TransferStatusFundsConverted TransferStatus = "funds_converted"
	TransferStatusCompleted      TransferStatus = "completed"
	TransferStatusFailed         TransferStatus = "failed"
	TransferStatusCancelled      TransferStatus = "cancelled"
)

type QuoteStatus string

const (
	QuoteStatusPending  QuoteStatus = "pending"
	QuoteStatusActive   QuoteStatus = "active"
	QuoteStatusExpired  QuoteStatus = "expired"
	QuoteStatusExecuted QuoteStatus = "executed"
)

type PaymentRequestStatus string

const (
	PaymentRequestStatusPending    PaymentRequestStatus = "pending"
	PaymentRequestStatusPaid       PaymentRequestStatus = "paid"
	PaymentRequestStatusCompleted  PaymentRequestStatus = "completed"
	PaymentRequestStatusSuccess    PaymentRequestStatus = "success"
	PaymentRequestStatusSuccessful PaymentRequestStatus = "successful"
	PaymentRequestStatusFailed     PaymentRequestStatus = "failed"
	PaymentRequestStatusCancelled  PaymentRequestStatus = "cancelled"
	PaymentRequestStatusCanceled   PaymentRequestStatus = "canceled"
	PaymentRequestStatusExpired    PaymentRequestStatus = "expired"
)

type PaymentLinkStatus string

const (
	PaymentLinkStatusActive   PaymentLinkStatus = "active"
	PaymentLinkStatusInactive PaymentLinkStatus = "inactive"
)

type CurrencyType string

const (
	CurrencyTypeFiat   CurrencyType = "fiat"
	CurrencyTypeCrypto CurrencyType = "crypto"
)

type Currency string

const (
	CurrencyNGN  Currency = "NGN"
	CurrencyUSD  Currency = "USD"
	CurrencyGHS  Currency = "GHS"
	CurrencyKES  Currency = "KES"
	CurrencyBTC  Currency = "BTC"
	CurrencyETH  Currency = "ETH"
	CurrencyUSDT Currency = "USDT"
	CurrencyUSDC Currency = "USDC"
)

type CountryCode string

const (
	CountryCodeNG CountryCode = "NG"
	CountryCodeGH CountryCode = "GH"
	CountryCodeKE CountryCode = "KE"
	CountryCodeUS CountryCode = "US"
)

type IdentificationType string

const (
	IdentificationTypePassport       IdentificationType = "passport"
	IdentificationTypeNationalID     IdentificationType = "national-id"
	IdentificationTypeDriversLicense IdentificationType = "drivers-license"
	IdentificationTypeSelfie         IdentificationType = "selfie"
)

type TransactionType string

const (
	TransactionTypeBuy        TransactionType = "buy"
	TransactionTypeSell       TransactionType = "sell"
	TransactionTypeDeposit    TransactionType = "deposit"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
	TransactionTypeConversion TransactionType = "conversion"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

type PaymentOptionType string

const (
	PaymentOptionTypeDeposit  PaymentOptionType = "deposit"
	PaymentOptionTypeWithdraw PaymentOptionType = "withdraw"
)

type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)
