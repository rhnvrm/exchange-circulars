package search

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rhnvrm/exchange-circulars/internal/models"
)

func TestRegister(t *testing.T) {
	dir := t.TempDir()
	docs := []*models.Circular{
		{CircularID: "a", Source: "nse", Title: "Settlement holiday T+1", PDFURL: "https://example.org/CMTR72149.pdf", CircularNo: "20261005-2", Stocks: []string{"RELIANCE"}, Tags: []string{"asm"}, Impact: "high", RawContent: "INE002A01018"},
		{CircularID: "b", Source: "bse", Title: "Holiday for settlement T+2", Description: "Futures and options", RawContent: "RELIANCE 20261005 unrelated 2"},
	}
	index, err := Open(dir, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	check := func(query string, n int, first string) {
		t.Helper()
		o, e := Parse(query, 20)
		if e != nil {
			t.Fatal(e)
		}
		r, e := index.Find(context.Background(), o)
		if e != nil {
			t.Fatal(e)
		}
		if r.Total != n || first != "" && r.Items[0].CircularID != first {
			t.Errorf("%q: got %+v", query, r)
		}
	}
	check("q=settlement+holiday", 2, "a")
	check("q=%22settlement+holiday%22", 1, "a")
	check("q=T%2B1", 1, "a")
	check("q=F%26O", 1, "b")
	check("q=INE002A01018", 1, "a")
	check("q=NSE%2FCMTR%2F", 1, "a")
	check("q=NSE%2FCMTR%2F72149", 1, "a")
	check("q=cmtr72149", 1, "a")
	check("q=20261005-2", 1, "a")
	check("q=reliance&sort=relevant", 2, "a")
	check("q=reliance&body=0", 1, "a")
	check("tag=asm&source=bse", 0, "")
	check("source=bse&source=nse&impact=high&stock=reliance", 1, "a")
	check("q=settlement&page=2&per_page=1", 2, "b")
	anchored, err := index.Find(context.Background(), Options{Text: "settlement", Size: 1, Page: 1, AnchorID: "b"})
	if err != nil || anchored.Page != 2 || len(anchored.Items) != 1 || anchored.Items[0].CircularID != "b" {
		t.Fatalf("anchored result %+v, %v", anchored, err)
	}
	index.Close()
	index, err = Open(dir, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	check("q=asm", 1, "a")
	next, err := Open(dir, docs[1:], index)
	if err != nil {
		t.Fatal(err)
	}
	check("q=asm", 1, "a")
	index.Retire()
	index = next
	defer index.Close()
	check("q=asm", 0, "")
}

func TestIndexRecoveryAndFilters(t *testing.T) {
	root := t.TempDir()
	docs := []*models.Circular{
		{CircularID: "a", Source: "nse", Category: "listing", Impact: "high", Title: "First", Tags: []string{"ipo"}},
		{CircularID: "b", Source: "bse", Category: "trading", Impact: "low", Title: "Second", Tags: []string{"ipo"}},
	}
	docs[0].Date.Time = time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	docs[1].Date.Time = docs[0].Date.AddDate(-1, 0, 0)
	idx, err := Open(root, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Open(root, []*models.Circular{docs[0], docs[0]}, idx); err == nil {
		t.Fatal("accepted duplicate ID")
	}
	if err = idx.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(idx.path, "index_meta.json"), []byte("bad data"), 0600); err != nil {
		t.Fatal(err)
	}
	idx, err = Open(root, docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	for raw, want := range map[string]string{
		"from=2026-05-01&to=2026-05-01": "a", "year=2025": "b", "tag=ipo&category=trading": "b", "sort=oldest": "b", "sort=-title": "b", "source=nse&impact=high": "a", "page=2&per_page=1": "b"} {
		o, e := Parse(raw, 50)
		if e != nil {
			t.Fatal(e)
		}
		result, e := idx.Find(context.Background(), o)
		if e != nil || len(result.Items) == 0 || result.Items[0].CircularID != want {
			t.Errorf("%s: %v %v", raw, result, e)
		}
		if o.Page == 2 && (result.Total != 2 || result.Topics["ipo"] != 2) {
			t.Error("pagination affected counts")
		}
	}
}

func TestNamePrefix(t *testing.T) {
	docs := []*models.Circular{
		{CircularID: "a", Title: "Public issue of Atomberg Technologies", Source: "bse"},
		{CircularID: "b", Title: "Trading update", Stocks: []string{"ATOMBERG"}, Source: "nse"},
		{CircularID: "c", Title: "Atomic 123456", RawContent: "Atomberg"},
	}
	index, err := Open(t.TempDir(), docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer index.Close()
	for raw, want := range map[string]int{
		"q=atom": 3, "q=atomb": 2, "q=atomberg": 3, "q=public+atom": 1, "q=atom&source=nse": 1,
		"q=atom&exact=1": 0, "q=%22atom%22": 0, "q=ato": 0, "q=1234": 0, "q=tomb": 0, "q=atom+issue": 0,
	} {
		o, err := Parse(raw, 20)
		if err != nil {
			t.Fatal(err)
		}
		result, err := index.Find(context.Background(), o)
		if err != nil || result.Total != want {
			t.Errorf("%s: got %d, want %d, error %v", raw, result.Total, want, err)
		}
	}
}

func TestSpellingFallback(t *testing.T) {
	idx, err := Open(t.TempDir(), []*models.Circular{
		{CircularID: "a", Source: "nse", Stocks: []string{"RELIANCE"}},
		{CircularID: "b", Source: "bse", Title: "Reliance issue"},
		{CircularID: "c", Source: "bse", Title: "Listed listings", RawContent: "reliancx"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	for _, tc := range []struct {
		raw, correction string
		total           int
	}{
		{"q=relinace", "reliance", 2},
		{"q=RELINACE&source=nse", "reliance", 1},
		{"q=relince", "reliance", 2},
		{"q=reliancce", "reliance", 2},
		{"q=reliancz", "reliance", 2},
		{"q=reliancx&source=nse", "", 0},
		{"q=relinace&exact=1", "", 0},
		{"q=%22relinace%22", "", 0},
		{"q=reliance", "", 2},
	} {
		o, err := Parse(tc.raw, 20)
		if err != nil {
			t.Fatal(err)
		}
		result, err := idx.Find(context.Background(), o)
		if err != nil || result.Total != tc.total || result.Correction != tc.correction {
			t.Errorf("%s got %d, correction %q, error %v", tc.raw, result.Total, result.Correction, err)
		}
	}
	ambiguous := Index{vocabulary: map[string]bool{"funds": true, "finds": true}}
	if got := ambiguous.correction("fonds"); got != "" {
		t.Errorf("unexpected ambiguous correction %q", got)
	}
}
