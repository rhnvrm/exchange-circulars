package main

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rhnvrm/exchange-circulars/internal/content"
	"github.com/rhnvrm/exchange-circulars/internal/templates"
)

func TestDirectory(t *testing.T) {
	renderer, err := templates.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	var stats []content.TaxonomyStat
	for i := 0; i < 32; i++ {
		slug := fmt.Sprintf("stock-%02d", i)
		stats = append(stats, content.TaxonomyStat{Name: strings.ToUpper(slug), Slug: slug, Count: 32 - i, LastUpdate: time.Unix(int64(i), 0)})
	}
	view := buildTaxonomyView(stats)
	state := &appState{stocks: view, tags: view}
	get := func(path string, fragment bool) string {
		t.Helper()
		req := httptest.NewRequest("GET", path, nil)
		if fragment {
			req.Header.Set("X-Register", "1")
		}
		w := httptest.NewRecorder()
		if err := renderDirectory(w, req, renderer, "https://example.org", state); err != nil {
			t.Fatal(err)
		}
		body := w.Body.String()
		if strings.Contains(body, "</html>") == fragment || w.Header().Get("Vary") != "X-Register" {
			t.Fatal("wrong response type")
		}
		return body
	}
	for _, dir := range []string{"/stocks/", "/tags/"} {
		body := get(dir, false)
		if strings.Count(body, "class=\"index-entry\"") != directorySize || strings.Contains(body, "stock-31/") {
			t.Fatal("expected only the first page")
		}
		body = get(dir+"?sort=name&initial=S&q=stock&page=2", true)
		if strings.Count(body, "class=\"index-entry\"") != 2 || !strings.Contains(body, dir+"stock-31/") || !strings.Contains(body, "initial=S&amp;q=stock&amp;sort=name") {
			t.Fatal("page links or filter state missing")
		}
		body = get(dir+"?sort=recent", true)
		if !strings.Contains(body, dir+"stock-31/") || strings.Contains(body, dir+"stock-00/") {
			t.Fatal("wrong recent order")
		}
		if !strings.Contains(get(dir+"?q=unknown", true), `id="no-results"`) {
			t.Fatal("missing empty state")
		}
	}

	state.tags = buildTaxonomyView([]content.TaxonomyStat{
		{Name: "margin", Slug: "margin", Count: 1},
		{Name: "margin-call", Slug: "margin-call", Count: 10},
		{Name: "margins", Slug: "margins", Count: 3},
	})
	all := get("/tags/?q=margin", true)
	exact, curated, other := strings.Index(all, "/tags/margin/"), strings.Index(all, "/tags/margins/"), strings.Index(all, "/tags/margin-call/")
	if exact < 0 || curated <= exact || other <= curated || strings.Count(all, `class="topic-label"`) != 1 {
		t.Fatal("tags should rank exact, curated, then ordinary matches")
	}
	only := get("/tags/?q=margin&topics=1", true)
	if strings.Count(only, `class="index-entry"`) != 1 || !strings.Contains(only, "/tags/margins/") {
		t.Fatal("expected only the curated match")
	}
}
