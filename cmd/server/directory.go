package main

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/rhnvrm/exchange-circulars/config"
	"github.com/rhnvrm/exchange-circulars/internal/content"
	"github.com/rhnvrm/exchange-circulars/internal/templates"
)

const directorySize = 30

type taxonomyView map[string][]*content.TaxonomyStat

// Prepare immutable orderings once per content refresh. Slug breaks ties across pages.
func buildTaxonomyView(stats []content.TaxonomyStat) taxonomyView {
	names := make([]*content.TaxonomyStat, len(stats))
	for i := range stats {
		names[i] = &stats[i]
	}
	slices.SortFunc(names, func(a, b *content.TaxonomyStat) int { return strings.Compare(a.Slug, b.Slug) })
	count := slices.Clone(names)
	slices.SortStableFunc(count, func(a, b *content.TaxonomyStat) int { return cmp.Compare(b.Count, a.Count) })
	recent := slices.Clone(count)
	slices.SortStableFunc(recent, func(a, b *content.TaxonomyStat) int { return b.LastUpdate.Compare(a.LastUpdate) })
	return taxonomyView{"name": names, "count": count, "recent": recent}
}

type directoryLink struct {
	Label, URL         string
	Selected, Disabled bool
}
type directoryRow struct {
	URL, Name, Share string
	Count            int
	Date             string
	Topic            bool
}

func renderDirectory(w http.ResponseWriter, r *http.Request, renderer *templates.Renderer, base string, s *appState) error {
	path := r.URL.Path
	view, title := s.tags, "Tags"
	if path == "/stocks/" {
		view, title = s.stocks, "Stocks"
	}
	params := r.URL.Query()
	isTags := path == "/tags/"
	topicsOnly := isTags && params.Get("topics") == "1"
	order := params.Get("sort")
	if _, ok := view[order]; !ok {
		order = "count"
	}
	items := view[order]
	q := params.Get("q")
	words := strings.Fields(strings.ToLower(q))
	initial := strings.ToUpper(params.Get("initial"))
	const alphabet = "#ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if len(initial) != 1 || !strings.Contains(alphabet, initial) {
		initial = ""
	}

	available := map[string]bool{"": true}
	matches := items
	filtering := topicsOnly || initial != "" || len(words) > 0
	if filtering {
		matches = nil
	}
	peak := 1
	for _, item := range items {
		if topicsOnly && !config.IsTopic(item.Slug) {
			continue
		}
		key := "#"
		if slug := item.Slug; slug != "" && slug[0] >= 'a' && slug[0] <= 'z' {
			pos := int(slug[0]-'a') + 1
			key = alphabet[pos : pos+1]
		}
		available[key] = true
		if initial != "" && key != initial {
			continue
		}
		if slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(item.Slug, word) }) {
			continue
		}
		peak = max(peak, item.Count)
		if filtering {
			matches = append(matches, item)
		}
	}
	// Preserve the selected ordering within each tier, without modifying the shared view.
	if isTags && len(words) > 0 && order == "count" {
		exact := strings.Join(words, "-")
		rank := func(slug string) int {
			if slug == exact {
				return 0
			}
			if config.IsTopic(slug) {
				return 1
			}
			return 2
		}
		slices.SortStableFunc(matches, func(a, b *content.TaxonomyStat) int { return cmp.Compare(rank(a.Slug), rank(b.Slug)) })
	}
	if isTags && params.Get("format") == "suggest" {
		tags := make([]string, 0, 8)
		for _, item := range matches {
			if !config.IsTopic(item.Slug) {
				tags = append(tags, item.Slug)
				if len(tags) == cap(tags) {
					break
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		return json.NewEncoder(w).Encode(tags)
	}
	last := max(1, (len(matches)+directorySize-1)/directorySize)
	page, _ := strconv.Atoi(params.Get("page"))
	page = min(last, max(1, page))
	makeLink := func(letter, sort string, n int, only bool) string {
		v := url.Values{}
		if only {
			v.Set("topics", "1")
		}
		if q != "" {
			v.Set("q", q)
		}
		if letter != "" {
			v.Set("initial", letter)
		}
		if sort != "count" {
			v.Set("sort", sort)
		}
		if n > 1 {
			v.Set("page", strconv.Itoa(n))
		}
		if len(v) == 0 {
			return path
		}
		return path + "?" + v.Encode()
	}
	link := func(letter, sort string, n int) string { return makeLink(letter, sort, n, topicsOnly) }
	var initials, orders []directoryLink
	for _, label := range strings.Split(" "+alphabet, "") {
		key := strings.TrimSpace(label)
		if key == "" {
			label = "All"
		}
		initials = append(initials, directoryLink{label, link(key, order, 1), initial == key, !available[key]})
	}
	for _, o := range []struct{ key, label string }{{"count", "Most notices"}, {"recent", "Newest"}, {"name", "A–Z"}} {
		if isTags && len(words) > 0 && o.key == "count" {
			o.label = "Best match"
		}
		orders = append(orders, directoryLink{o.label, link(initial, o.key, 1), o.key == order, false})
	}
	start := (page - 1) * directorySize
	var rows []directoryRow
	for _, item := range matches[start:min(len(matches), start+directorySize)] {
		rows = append(rows, directoryRow{path + url.PathEscape(item.Slug) + "/", item.Name, strconv.FormatFloat(float64(item.Count)/float64(peak), 'f', 5, 64), item.Count, item.LastUpdate.Format("02 Jan 2006"), isTags && config.IsTopic(item.Slug)})
	}
	columns := [][]directoryRow{rows}
	if len(rows) > directorySize/2 {
		mid := (len(rows) + 1) / 2
		columns = [][]directoryRow{rows[:mid], rows[mid:]}
	}
	name := "page-terms"
	w.Header().Add("Vary", "X-Register")
	if r.Header.Get("X-Register") == "1" {
		name = "directory"
	}
	return renderer.Render(w, name, map[string]any{
		"Title": title, "BaseURL": base, "Path": path, "IsStocks": title == "Stocks", "Query": q, "Order": order, "Initial": initial,
		"TopicsOnly": topicsOnly, "AllURL": makeLink(initial, order, 1, false), "TopicsURL": makeLink(initial, order, 1, true),
		"Active": topicsOnly || q != "" || initial != "" || order != "count", "Orders": orders, "Initials": initials, "Columns": columns,
		"Count": len(matches), "Page": page, "Last": last, "Directory": true, "Pages": pageLinks(page, last, func(n int) string { return link(initial, order, n) }),
		"Prev": link(initial, order, page-1), "Next": link(initial, order, page+1),
	})
}
