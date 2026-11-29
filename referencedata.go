package yellowcard

// ReferenceDataService covers the Reference Data lookups of the Payments API
// docs section: rates, channels, networks, country config and balances. The
// SDK never caches them; every call sends a request.
type ReferenceDataService struct{ client *httpClient }
