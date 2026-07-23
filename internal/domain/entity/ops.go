package entity

import (
	"time"

	"github.com/XoDeR/digital-wallet-go/pkg/uuidv7"
)

type ReconStatus string

const (
	ReconStatusOK        ReconStatus = "ok"
	ReconStatusImbalance ReconStatus = "imbalance"
)

type ReconciliationRun struct {
	ID          uuidv7.UUID
	Status      ReconStatus
	DebitTotal  int64
	CreditTotal int64
	Imbalance   int64
	Details     []byte
	Notes       string
	StartedAt   time.Time
	FinishedAt  time.Time
}

type SuspiciousEvent struct {
	ID        uuidv7.UUID
	ActorKey  string
	Action    string
	Reason    string
	Metadata  []byte
	CreatedAt time.Time
}
