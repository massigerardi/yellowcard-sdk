// Package shared holds the types that more than one service package uses:
// APIError and ValidationError with their Is* predicates,
// ShouldLookUpBeforeResubmit with its UnreadableResponseError marker, Amount,
// Timestamp, the Status, EventType, ChannelType, CustomerType, AccountType,
// DateField, SortOrder, CustodyStatus and CustodyDestinationType enums,
// CustomerDetails, FiatAccount, FiatMetaData, Payment, CryptoChannel,
// CryptoChannelNetwork and CustodyTransaction.
//
// Integrators import it to inspect errors and to build request amounts and
// enum values for the referencedata, receives, payments, sends, vaults and
// transactions packages.
package shared
