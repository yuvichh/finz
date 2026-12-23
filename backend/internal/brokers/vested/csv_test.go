package vested

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"finz/internal/store"
)

func TestParseAndUpsert(t *testing.T) {
	csv := "Symbol,Quantity,Average Price\nVOO,6.5,482.00\nAAPL,2,172.10\n"
	preview, err := Parse(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if preview.Count != 2 || preview.Rows[0].AvgBuyPriceMinor != 48200 {
		t.Fatalf("%+v", preview)
	}
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "finz.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	previewOnly, err := Import(ctx, st, preview, false)
	if err != nil {
		t.Fatal(err)
	}
	if previewOnly.HoldingsUpserted != 2 {
		t.Fatal(previewOnly)
	}
	listed, _ := st.ListHoldings(ctx)
	if len(listed) != 0 {
		t.Fatalf("preview should not write, got %d", len(listed))
	}
	committed, err := Import(ctx, st, preview, true)
	if err != nil {
		t.Fatal(err)
	}
	if committed.HoldingsUpserted != 2 {
		t.Fatal(committed)
	}
	again, err := Import(ctx, st, preview, true)
	if err != nil {
		t.Fatal(err)
	}
	listed, _ = st.ListHoldings(ctx)
	if len(listed) != 2 {
		t.Fatalf("reimport duplicated: %d", len(listed))
	}
	if again.Holdings[0].Currency != "USD" {
		t.Fatalf("currency %s", again.Holdings[0].Currency)
	}
}
