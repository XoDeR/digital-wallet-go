package entity

import (
	"testing"

	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

func TestNewPairEntriesBalanced(t *testing.T) {
	entries, err := NewPairEntries(
		uuidv7.MustParse("019f9000-0001-7000-8000-000000000099"),
		uuidv7.MustParse("019f9000-0001-7000-8000-000000000001"),
		uuidv7.MustParse("019f9000-0001-7000-8000-000000000002"),
		1000,
		"USD",
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateBalanced(entries); err != nil {
		t.Fatal(err)
	}
}

func TestValidateBalancedUnbalanced(t *testing.T) {
	entries := []LedgerEntry{
		{Direction: DirectionDebit, AmountMinor: 100, Currency: "USD"},
		{Direction: DirectionCredit, AmountMinor: 50, Currency: "USD"},
	}
	if err := ValidateBalanced(entries); err == nil {
		t.Fatal("expected unbalanced error")
	}
}
