package shared

// Status is the lifecycle state of a payment, send or receive. It is an open
// set: unknown values decode unchanged and are never normalized. Values come
// from the status enum on reference/get-send.md and reference/get-receive.md
// and are lowercase as in the spec (CD-10). A Status is never compared with an
// EventType.
type Status string

// The Status values the spec documents.
const (
	StatusPreCreated               Status = "pre_created"
	StatusCreated                  Status = "created"
	StatusPendingApproval          Status = "pending_approval"
	StatusPendingKYC               Status = "pending_kyc"
	StatusProcess                  Status = "process"
	StatusProcessing               Status = "processing"
	StatusPending                  Status = "pending"
	StatusPendingRefund            Status = "pending_refund"
	StatusPendingLiquidity         Status = "pending_liquidity"
	StatusPendingProvider          Status = "pending_provider"
	StatusPendingProviderLiquidity Status = "pending_provider_liquidity"
	StatusRefundProcessing         Status = "refund_processing"
	StatusComplete                 Status = "complete"
	StatusExpired                  Status = "expired"
	StatusFailed                   Status = "failed"
	StatusDenied                   Status = "denied"
	StatusRefunded                 Status = "refunded"
	StatusCancelled                Status = "cancelled"
	StatusRejected                 Status = "rejected"
	StatusRefundFailed             Status = "refund_failed"
	StatusPendingSettlement        Status = "pending_settlement"
	StatusPendingConfirmation      Status = "pending_confirmation"
	StatusPendingHashConfirmation  Status = "pending_hash_confirmation"
	StatusHashConfirmationReceived Status = "hash_confirmation_received"
	StatusSettlementPending        Status = "settlement_pending"
	StatusSettlementProcessing     Status = "settlement_processing"
	StatusSettlementComplete       Status = "settlement_complete"
	StatusSettlementFailed         Status = "settlement_failed"
	StatusPendingDocument          Status = "pending_document"
	StatusDocumentCompleted        Status = "document_completed"
)

// IsTerminal reports whether s is terminal: YellowCard moves the transaction
// no further unless the caller makes a new request. It is true for complete,
// failed, denied, expired, cancelled, refunded, refund_failed, rejected,
// settlement_complete and settlement_failed. A complete receive can still be
// refunded, a refund_failed receive can be refunded again, and a cancelled
// receive is refunded if a payment arrives late. Unknown values, including
// differently cased spellings, return false (CD-56).
func (s Status) IsTerminal() bool {
	switch s {
	case StatusComplete, StatusFailed, StatusDenied, StatusExpired,
		StatusCancelled, StatusRefunded, StatusRefundFailed, StatusRejected,
		StatusSettlementComplete, StatusSettlementFailed:
		return true
	}
	return false
}

// IsPendingAction reports whether s is pending action: YellowCard waits for
// the caller to Accept or Deny. It is true only for pending_approval, which
// expires after 5 minutes (10 in the sandbox) if unanswered. Unknown values,
// including differently cased spellings, return false (CD-56).
func (s Status) IsPendingAction() bool {
	switch s {
	case StatusPendingApproval:
		return true
	}
	return false
}

// ChannelType is the kind of payment channel. It is an open set: unknown
// values decode unchanged and are never normalized. Values come from
// reference/get-channels.md, reference/submit-send-africa.md,
// reference/submit-receive-africa.md and
// reference/get-transaction-fee-config.md (CD-25).
type ChannelType string

// The ChannelType values the spec documents.
const (
	ChannelTypeBank          ChannelType = "bank"
	ChannelTypeMomo          ChannelType = "momo"
	ChannelTypeP2P           ChannelType = "p2p"
	ChannelTypeEFT           ChannelType = "eft"
	ChannelTypeCard          ChannelType = "card"
	ChannelTypeYellowCardPin ChannelType = "yellowCardPin"
	ChannelTypeP2PMomo       ChannelType = "p2pmomo"
	ChannelTypeHighVolumeOTC ChannelType = "highvolumeotc"
	ChannelTypeVirtualBank   ChannelType = "virtualbank"
)

// CustomerType says whether the customer is a person or a business. It is an
// open set: unknown values decode unchanged and are never normalized. Values
// come from the customerType field on reference/submit-send-africa.md and
// reference/submit-receive-africa.md.
type CustomerType string

// The CustomerType values the spec documents.
const (
	CustomerTypeRetail      CustomerType = "retail"
	CustomerTypeInstitution CustomerType = "institution"
)

// AccountType is the kind of account in a send destination or receive source.
// It is an open set: unknown values decode unchanged and are never normalized.
// Values come from the accountType field on reference/submit-send-africa.md
// and reference/submit-receive-africa.md.
type AccountType string

// The AccountType values the spec documents.
const (
	AccountTypeBank AccountType = "bank"
	AccountTypeMomo AccountType = "momo"
)

// DateField is the timestamp field a list filters or sorts by. It is an open
// set: the SDK sends unknown values unchanged. Values come from the rangeBy
// and sortBy enums on reference/list-receives.md.
type DateField string

// The DateField values the spec documents.
const (
	DateFieldCreatedAt DateField = "createdAt"
	DateFieldUpdatedAt DateField = "updatedAt"
)

// SortOrder is the direction a list is sorted in. It is an open set: the SDK
// sends unknown values unchanged. Values come from the orderBy enum on
// reference/list-receives.md.
type SortOrder string

// The SortOrder values the spec documents.
const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)
