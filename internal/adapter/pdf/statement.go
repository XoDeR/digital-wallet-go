package pdf

import (
	"bytes"
	"fmt"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/usecase"
	"github.com/jung-kurt/gofpdf"
)

func RenderStatement(data *usecase.StatementData) ([]byte, error) {
	doc := gofpdf.New("P", "mm", "A4", "")
	doc.SetTitle("Wallet Statement", false)
	doc.AddPage()
	doc.SetFont("Arial", "B", 16)
	doc.Cell(40, 10, "Digital Wallet Statement")
	doc.Ln(12)
	doc.SetFont("Arial", "", 11)
	doc.Cell(40, 8, fmt.Sprintf("Wallet: %s", data.Wallet.ID.String()))
	doc.Ln(6)
	doc.Cell(40, 8, fmt.Sprintf("Currency: %s", data.Wallet.Currency))
	doc.Ln(6)
	doc.Cell(40, 8, fmt.Sprintf("Period: %s to %s", data.From.Format(time.RFC3339), data.To.Format(time.RFC3339)))
	doc.Ln(6)
	doc.Cell(40, 8, fmt.Sprintf("Opening balance (minor): %d", data.OpeningBalance))
	doc.Ln(6)
	doc.Cell(40, 8, fmt.Sprintf("Closing balance (minor): %d", data.ClosingBalance))
	doc.Ln(12)
	doc.SetFont("Arial", "B", 11)
	doc.Cell(45, 8, "Timestamp")
	doc.Cell(30, 8, "Direction")
	doc.Cell(35, 8, "Amount")
	doc.Cell(70, 8, "Transaction")
	doc.Ln(8)
	doc.SetFont("Arial", "", 10)
	for _, e := range data.Entries {
		txn := e.TransactionID.String()
		if len(txn) > 18 {
			txn = txn[:18] + "..."
		}
		doc.Cell(45, 7, e.CreatedAt.UTC().Format("2006-01-02 15:04"))
		doc.Cell(30, 7, string(e.Direction))
		doc.Cell(35, 7, fmt.Sprintf("%d %s", e.AmountMinor, e.Currency))
		doc.Cell(70, 7, txn)
		doc.Ln(7)
	}
	if len(data.Entries) == 0 {
		doc.Cell(40, 8, "(no entries in range)")
	}
	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
