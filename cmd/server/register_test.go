package main

import (
	"encoding/json"
	"encoding/xml"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rhnvrm/exchange-circulars/internal/content"
	"github.com/rhnvrm/exchange-circulars/internal/models"
	"github.com/rhnvrm/exchange-circulars/internal/search"
	"github.com/rhnvrm/exchange-circulars/internal/templates"
)

func TestRegisterEndpoints(t *testing.T) {
	c := &models.Circular{CircularID: "one", Title: "Margin", Source: "mcx", Impact: "high", Category: "trading", Stocks: []string{"RELIANCE"}, Tags: []string{"asm", "surveillance"}, RawContent: "## Key Points\n- Important <data>\n## Important Dates\n- 5 June 2026"}
	extractSections(c)
	c.Date.Time = time.Date(2026, 6, 5, 0, 0, 0, 0, time.UTC)
	older := &models.Circular{CircularID: "two", Title: "Settlement", Source: "bse"}
	older.Date.Time = c.Date.AddDate(0, 0, -1)
	idx, err := search.Open(t.TempDir(), []*models.Circular{c, older}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	renderer, err := templates.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	var state atomic.Pointer[appState]
	state.Store(&appState{search: idx, index: &content.SiteIndex{ByTag: map[string][]*models.CircularSummary{"asm": {c.ToSummary()}}, ByStock: map[string][]*models.CircularSummary{"reliance": {c.ToSummary()}}}, circularByID: map[string]*models.Circular{c.CircularID: c}})
	router := chi.NewRouter()
	registerRoutes(router, renderer, "http://example.org", &state, &sync.RWMutex{})
	get := func(url string, status int) string {
		t.Helper()
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		if rec.Code != status {
			t.Fatalf("%s got %d", url, rec.Code)
		}
		return rec.Body.String()
	}
	for _, path := range []string{"/search?q=margin&source=mcx", "/stocks/reliance/?impact=high", "/tags/asm/?stock=reliance", "/circulars/mcx/?category=trading", "/?q=margin&tag=asm"} {
		if s := get(path, 200); !strings.Contains(s, `data-id="one"`) || !strings.Contains(s, "</html>") {
			t.Fatal(path)
		}
	}
	for _, tc := range []struct {
		path, contentType string
		status            int
		fragment          bool
	}{
		{"/tags/no-such-tag/", "text/html", 404, false},
		{"/?from=2026-02-30", "text/html", 400, false},
		{"/?from=2026-02-30", "text/plain", 400, true},
		{"/api/search?from=2026-02-30", "application/json", 400, false},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		req.Header.Set("Accept", "text/html")
		if tc.fragment {
			req.Header.Set("X-Register", "1")
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != tc.status || !strings.HasPrefix(rec.Header().Get("Content-Type"), tc.contentType) {
			t.Errorf("%s returned %d %s", tc.path, rec.Code, rec.Header().Get("Content-Type"))
		}
		if tc.contentType == "text/html" && (!strings.Contains(rec.Body.String(), "Browse notices") || !strings.Contains(rec.Body.String(), "<footer")) {
			t.Errorf("%s lacks recovery links or footer", tc.path)
		}
	}
	var api struct {
		Total int
		Items []struct {
			ID string `json:"circular_id"`
		}
	}
	if err := json.Unmarshal([]byte(get("/api/search?q=margin&source=mcx", 200)), &api); err != nil || api.Total != 1 || api.Items[0].ID != "one" {
		t.Fatalf("api: %+v %v", api, err)
	}
	for _, path := range []string{"/feed.xml?q=margin&tag=asm", "/stocks/reliance/feed.xml", "/circulars/mcx/feed.xml", "/tags/asm/feed.xml"} {
		var rss struct {
			Titles []string `xml:"channel>item>title"`
		}
		if err := xml.Unmarshal([]byte(get(path, 200)), &rss); err != nil || len(rss.Titles) != 1 || rss.Titles[0] != "Margin" {
			t.Fatalf("%s %v", path, err)
		}
	}
	if s := get("/preview/one", 200); !strings.Contains(s, "Important &lt;data&gt;") || !strings.Contains(s, "5 June 2026") {
		t.Fatal(s)
	}
	if html := get("/tags/asm/?tag=surveillance&sort=oldest&per_page=5", 200); !strings.Contains(html, `href="/feed.xml?tag=surveillance&amp;tag=asm"`) || !strings.Contains(html, `data-id="one"`) {
		t.Fatal("missing combined subscription or result")
	}
	for _, path := range []string{"/feed.xml?tag=asm&tag=surveillance", "/tags/asm/feed.xml?tag=surveillance"} {
		if !strings.Contains(get(path, 200), "<item>") {
			t.Errorf("no matching feed item for %s", path)
		}
	}
	if strings.Contains(get("/tags/asm/feed.xml?tag=unrelated", 200), "<item>") {
		t.Fatal("feed ignored second tag")
	}
	if strings.Contains(get("/?tag=asm&tag=unrelated", 200), `data-id="one"`) {
		t.Fatal("register ignored second tag")
	}
	html := get("/?tag=asm&impact=high", 200)
	if !strings.Contains(html, `href="/?impact=high&amp;source=mcx&amp;tag=asm"`) || !strings.Contains(html, `class="source" data-register`) {
		t.Fatal("missing contextual source link")
	}
	var ordered struct {
		Titles []string `xml:"channel>item>title"`
	}
	if err := xml.Unmarshal([]byte(get("/feed.xml?sort=oldest&page=2&per_page=1", 200)), &ordered); err != nil || strings.Join(ordered.Titles, ",") != "Margin,Settlement" {
		t.Fatalf("expected newest-first feed independent of table controls, got %v (%v)", ordered.Titles, err)
	}
	feed := get("/feed.xml?tag=mutual-fund&tag=bandhan", 200)
	if !strings.Contains(feed, "<title>Mutual Fund · Bandhan | Exchange Circulars</title>") {
		t.Fatal("missing subscription title")
	}
	get("/tags/unknown/", 404)
	get("/api/search?from=2026-12-12&to=2025-12-12", 400)
	get("/api/search?per_page=300", 400)
}
