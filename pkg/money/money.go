package money

import (
	"fmt"
	"math"
)

// Convert converts amountMinor from fromCCY to toCCY using rate (units of to per 1 from).
// Both currencies are assumed to use the same minor-unit exponent (2 for USD/EUR/GBP).
func Convert(amountMinor int64, rate float64) (int64, error) {
	if amountMinor <= 0 {
		return 0, fmt.Errorf("amount must be positive")
	}
	if rate <= 0 {
		return 0, fmt.Errorf("rate must be positive")
	}
	converted := math.Round(float64(amountMinor) * rate)
	if converted < 1 {
		return 0, fmt.Errorf("converted amount rounds to zero")
	}
	return int64(converted), nil
}
