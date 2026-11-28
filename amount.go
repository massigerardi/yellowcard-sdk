package yellowcard

import "github.com/shopspring/decimal"

// Amount is a decimal money value. It wraps shopspring/decimal so amounts
// never pass through float64.
type Amount struct{ decimal.Decimal }
