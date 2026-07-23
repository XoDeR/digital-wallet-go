package usecase_test

import (
	"sync"
	"testing"

	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/pkg/money"
	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

func TestMoneyConvert(t *testing.T) {
	got, err := money.Convert(10000, 0.92)
	if err != nil {
		t.Fatal(err)
	}
	if got != 9200 {
		t.Fatalf("got %d want 9200", got)
	}
}

func TestConcurrentBalanceMath(t *testing.T) {
	// Unit-level race on shared balance simulation (integration tests cover DB locks).
	var mu sync.Mutex
	balance := int64(10_000)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			defer mu.Unlock()
			if balance >= 100 {
				balance -= 100
			}
		}()
	}
	wg.Wait()
	if balance != 5_000 {
		t.Fatalf("got %d", balance)
	}
}

func TestRefundReversesDirections(t *testing.T) {
	txnID := uuidv7.New()
	entries, err := entity.NewPairEntries(txnID, uuidv7.New(), uuidv7.New(), 500, "USD")
	if err != nil {
		t.Fatal(err)
	}
	reversed := make([]entity.LedgerEntry, 0, len(entries))
	for _, e := range entries {
		dir := entity.DirectionCredit
		if e.Direction == entity.DirectionCredit {
			dir = entity.DirectionDebit
		}
		reversed = append(reversed, entity.LedgerEntry{
			Direction: dir, AmountMinor: e.AmountMinor, Currency: e.Currency,
		})
	}
	if err := entity.ValidateBalanced(reversed); err != nil {
		t.Fatal(err)
	}
}
