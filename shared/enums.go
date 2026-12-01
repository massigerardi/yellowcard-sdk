package shared

// Status is the lifecycle state of a payment, send or receive. It is an open
// set: unknown values decode unchanged and are never normalized. Values come
// from the status enum on reference/get-send.md and reference/get-receive.md
// and are lowercase as in the spec (CD-10). A Status is never compared with an
// EventType.
type Status string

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

// EventType is the name of a webhook event, uppercase and dotted
// (RECEIVE.COMPLETE) as on webhooks-api.md and events-api.md (CD-11). It is an
// open set: unknown values decode unchanged and are never normalized. The
// event constants (SEND.*, RECEIVE.*, CUSTODY.*) are added by WHK-03.
type EventType string

// ChannelType is the kind of payment channel. It is an open set: unknown
// values decode unchanged and are never normalized. Values come from
// reference/get-channels.md, reference/submit-send-africa.md,
// reference/submit-receive-africa.md and
// reference/get-transaction-fee-config.md (CD-25).
type ChannelType string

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

const (
	CustomerTypeRetail      CustomerType = "retail"
	CustomerTypeInstitution CustomerType = "institution"
)

// AccountType is the kind of account in a send destination or receive source.
// It is an open set: unknown values decode unchanged and are never normalized.
// Values come from the accountType field on reference/submit-send-africa.md
// and reference/submit-receive-africa.md.
type AccountType string

const (
	AccountTypeBank AccountType = "bank"
	AccountTypeMomo AccountType = "momo"
)

// DateField is the timestamp field a list filters or sorts by. It is an open
// set: the SDK sends unknown values unchanged. Values come from the rangeBy
// and sortBy enums on reference/list-receives.md.
type DateField string

const (
	DateFieldCreatedAt DateField = "createdAt"
	DateFieldUpdatedAt DateField = "updatedAt"
)

// SortOrder is the direction a list is sorted in. It is an open set: the SDK
// sends unknown values unchanged. Values come from the orderBy enum on
// reference/list-receives.md.
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)
