package main

import (
	"context"
	"encoding/json"
	"log"
	"maps"
	"net/http"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/rhnvrm/exchange-circulars/config"
	"github.com/rhnvrm/exchange-circulars/internal/handlers"
	"github.com/rhnvrm/exchange-circulars/internal/search"
	"github.com/rhnvrm/exchange-circulars/internal/templates"
)

var topics = config.Topics()
var sources = []string{"nse", "bse", "sebi", "rbi", "msei", "mcx", "indiainx"}

func registerRoutes(router chi.Router, renderer *templates.Renderer, base string, current *atomic.Pointer[appState], readers *sync.RWMutex) {
	// Bound simultaneous full-archive requests on small hosts.
	slots := make(chan struct{}, 4)
	serve := func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		api := path == "/api/search"
		feed := strings.HasSuffix(path, "/feed.xml")
		size := 50
		if api {
			size = 20
		}
		params := r.URL.Query()
		for _, key := range []string{"source", "tag", "stock"} {
			if val := chi.URLParam(r, key); val != "" {
				if key == "tag" {
					params.Add(key, val)
				} else {
					params.Set(key, val)
				}
			}
		}
		fail := func(status int, msg string) {
			if api {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				json.NewEncoder(w).Encode(map[string]string{"error": msg})
				return
			}
			if !feed && r.Header.Get("X-Register") != "1" && strings.Contains(r.Header.Get("Accept"), "text/html") {
				renderPageError(w, renderer, status, msg)
				return
			}
			http.Error(w, msg, status)
		}
		o, err := search.Parse(params.Encode(), size)
		if err != nil {
			fail(400, err.Error())
			return
		}
		params.Del("tag")
		for _, tag := range o.Tags {
			params.Add("tag", tag)
		}
		if feed {
			o.Page = 1
			o.Size = 50
			o.Sort = "newest"
		}
		if !api && !feed && r.Header.Get("X-Register") == "1" {
			o.AnchorID = r.Header.Get("X-Register-Anchor")
		}
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-ctx.Done():
			fail(503, "Search busy")
			return
		}
		var state *appState
		result, err := func() (search.Result, error) {
			readers.RLock()
			defer readers.RUnlock()
			state = current.Load()
			return state.search.Find(ctx, o)
		}()
		if err != nil {
			log.Printf("register search: %v", err)
			fail(503, "Search unavailable")
			return
		}
		matched := o
		if result.Correction != "" {
			matched.Text = result.Correction
		}
		if api {
			writeSearchJSON(w, result, base, matched)
			return
		}
		params.Del("page")
		// Subscriptions follow new matches regardless of the table's current order or size.
		feedParams := maps.Clone(params)
		var correctedURL, literalURL string
		if result.Correction != "" {
			corrected := maps.Clone(params)
			corrected.Set("q", result.Correction)
			correctedURL = "/?" + corrected.Encode()
			literal := maps.Clone(params)
			literal.Set("exact", "1")
			literalURL = "/?" + literal.Encode()
			feedParams.Set("q", result.Correction)
		}
		feedParams.Del("per_page")
		feedParams.Del("sort")
		feedURL := "/feed.xml"
		if len(feedParams) > 0 {
			feedURL += "?" + feedParams.Encode()
		}
		if feed {
			handlers.GenerateRSSFeed(w, handlers.FeedOptions{Title: feedTitle(matched), Description: "Indian securities market notices", Link: base + "/?" + params.Encode(), SelfLink: base + r.URL.RequestURI(), BaseURL: base}, result.Items)
			return
		}
		if (chi.URLParam(r, "tag") != "" && len(state.index.ByTag[strings.ToLower(chi.URLParam(r, "tag"))]) == 0) ||
			(chi.URLParam(r, "stock") != "" && len(state.index.ByStock[o.Stock]) == 0) {
			missingPage(w, r, renderer)
			return
		}
		title := "Exchange notices"
		switch {
		case o.Text != "":
			title = "Search results for " + o.Text
		case o.Stock != "":
			title = "Stock: " + strings.ToUpper(o.Stock)
		case len(o.Tags) > 0:
			title = "Tag: " + strings.Join(o.Tags, " + ")
		case len(o.Sources) > 0:
			title = strings.ToUpper(strings.Join(o.Sources, ", ")) + " circulars"
		}
		// Build links from the same query, including any filters inherited from the path.
		pageURL := func(page int) string {
			params.Set("page", strconv.Itoa(page))
			return "/?" + params.Encode()
		}
		nav := map[string]string{}
		params.Del("source")
		nav["all"] = "/?" + params.Encode()
		for _, source := range sources {
			params.Set("source", source)
			nav[source] = "/?" + params.Encode()
		}
		params.Del("source")
		for _, source := range o.Sources {
			params.Add("source", source)
		}

		if o.Category != "" {
			// Keep the selected option visible even when no documents match.
			if _, ok := result.Categories[o.Category]; !ok {
				result.Categories[o.Category] = 0
			}
		}
		pageParams := r.URL.Query()
		pageParams.Del("page")
		groups := topicGroups(result.Topics, o.Tags)
		data := map[string]any{
			"Match": matched, "CorrectedURL": correctedURL, "LiteralURL": literalURL,
			"PageParams": pageParams, "Title": title, "Path": path, "BaseURL": base, "FeedURL": feedURL, "FeedTitle": feedTitle(matched), "Filter": o, "Nav": nav, "Sources": sources,
			"Topics": groups, "Result": result, "TotalCount": result.Total, "Circulars": result.Items,
			"Pages": pageLinks(result.Page, result.TotalPages, pageURL),
			"First": pageURL(1), "Prev": pageURL(max(1, result.Page-1)), "Next": pageURL(result.Page + 1),
			"Active": o.Text != "" || len(o.Tags) > 0 || o.Stock != "" || len(o.Sources) > 0 || o.Sort != "" || o.From != "" || o.To != "" || o.Impact != "" || o.Category != "" || o.Metadata || o.Exact,
		}
		name := "explorer"
		w.Header().Add("Vary", "X-Register")
		w.Header().Add("Vary", "X-Register-Anchor")
		if r.Header.Get("X-Register") == "1" {
			name = "register"
		}
		if err := renderer.Render(w, name, data); err != nil {
			log.Print(err)
		}
	}
	for _, path := range []string{"/", "/search", "/api/search", "/circulars/", "/circulars/{source}/", "/tags/{tag}/", "/stocks/{stock}/", "/feed.xml", "/circulars/feed.xml", "/circulars/{source}/feed.xml", "/tags/{tag}/feed.xml", "/stocks/{stock}/feed.xml"} {
		router.Get(path, serve)
	}
	router.Get("/preview/{id}", func(w http.ResponseWriter, r *http.Request) {
		state := current.Load()
		c := state.circularByID[chi.URLParam(r, "id")]
		if c == nil {
			http.NotFound(w, r)
			return
		}
		if err := renderer.Render(w, "preview", map[string]any{"Circular": c, "Related": state.related(c)}); err != nil {
			log.Print(err)
		}
	})
}

func topicGroups(counts map[string]int, selected []string) []config.Group {
	seen := map[string]bool{}
	var frequent []string
	for _, g := range topics {
		for _, t := range g.Tags {
			if counts[t] > 1 && !seen[t] {
				frequent = append(frequent, t)
				seen[t] = true
			}
		}
	}
	sort.SliceStable(frequent, func(i, j int) bool { return counts[frequent[i]] > counts[frequent[j]] })
	frequent = frequent[:min(len(frequent), 7)]
	seen = map[string]bool{}
	var groups []config.Group
	if len(frequent) > 0 {
		groups = append(groups, config.Group{Name: "Frequent topics", Tags: frequent})
	}
	for _, t := range frequent {
		seen[t] = true
	}
	for _, g := range topics {
		part := config.Group{Name: g.Name}
		for _, t := range g.Tags {
			if !seen[t] && (counts[t] > 0 || slices.Contains(selected, t)) {
				part.Tags = append(part.Tags, t)
				seen[t] = true
			}
		}
		if len(part.Tags) > 0 {
			groups = append(groups, part)
		}
	}
	other := config.Group{Name: "Other tags"}
	for _, t := range selected {
		if !seen[t] {
			other.Tags = append(other.Tags, t)
		}
	}
	if len(other.Tags) > 0 {
		groups = append(groups, other)
	}
	return groups
}

func writeSearchJSON(w http.ResponseWriter, r search.Result, base string, o search.Options) {
	items := make([]map[string]any, 0, len(r.Items))
	for _, c := range r.Items {
		item := map[string]any{"circular_id": c.CircularID, "circular_no": c.CircularNo, "title": c.Title, "description": c.Description, "date": c.Date.Format(time.DateOnly), "source": c.Source, "category": c.Category, "url": base + c.Permalink(), "tags": c.Tags, "stocks": c.Stocks, "impact": c.Impact}
		if excerpt := search.Excerpt(c, o); excerpt != "" {
			item["highlights"] = map[string]string{"content": excerpt}
		}
		items = append(items, item)
	}
	w.Header().Set("Content-Type", "application/json")
	payload := map[string]any{"items": items, "total": r.Total, "page": r.Page, "total_pages": r.TotalPages, "facets": map[string]any{"source": r.Sources, "category": r.Categories, "impact": r.Impacts, "tag": topicCounts(r.Topics)}}
	if r.Correction != "" {
		payload["correction"] = r.Correction
	}
	json.NewEncoder(w).Encode(payload)
}

func topicCounts(counts map[string]int) map[string]int {
	m := map[string]int{}
	for _, g := range topics {
		for _, t := range g.Tags {
			if counts[t] > 0 {
				m[t] = counts[t]
			}
		}
	}
	return m
}
