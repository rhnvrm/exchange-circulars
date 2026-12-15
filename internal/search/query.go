package search

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/blevesearch/bleve/v2"
	"github.com/blevesearch/bleve/v2/search/query"
	"github.com/rhnvrm/exchange-circulars/internal/models"
)

type Options struct {
	AnchorID                                      string // Keep this notice in view when a row refines the search.
	Text, Stock, Category, Impact, From, To, Sort string
	Sources, Tags                                 []string
	Metadata, Exact                               bool
	Page, Size                                    int
}

func Parse(raw string, size int) (Options, error) {
	v, err := url.ParseQuery(raw)
	if err != nil {
		return Options{}, err
	}
	o := Options{
		Text: strings.TrimSpace(v.Get("q")), Stock: strings.ToLower(strings.TrimSpace(v.Get("stock"))),
		Category: v.Get("category"), Impact: v.Get("impact"), From: v.Get("from"), To: v.Get("to"),
		Sort: v.Get("sort"), Metadata: v.Get("body") == "0", Exact: v.Get("exact") == "1", Page: 1, Size: size,
	}
	for _, rawTag := range v["tag"] {
		tag := slug(strings.TrimSpace(rawTag))
		if tag != "" && !o.HasTag(tag) {
			if len(o.Tags) >= 20 {
				return o, fmt.Errorf("use up to 20 tags")
			}
			o.Tags = append(o.Tags, tag)
		}
	}
	for _, source := range v["source"] {
		for _, s := range strings.Split(source, ",") {
			if s != "" {
				o.Sources = append(o.Sources, strings.ToLower(s))
			}
		}
	}
	if y := v.Get("year"); y != "" {
		if o.From == "" {
			o.From = y + "-01-01"
		}
		if o.To == "" {
			o.To = y + "-12-31"
		}
	}
	for _, d := range []string{o.From, o.To} {
		if d != "" {
			if _, err := time.Parse(time.DateOnly, d); err != nil {
				return o, fmt.Errorf("use YYYY-MM-DD dates")
			}
		}
	}
	if o.To != "" && o.From > o.To {
		return o, fmt.Errorf("start date must be on or before end date")
	}
	if v.Get("page") != "" {
		o.Page, err = strconv.Atoi(v.Get("page"))
		if err != nil || o.Page < 1 || o.Page > 1000000 {
			return o, fmt.Errorf("invalid page")
		}
	}
	if v.Get("per_page") != "" {
		o.Size, err = strconv.Atoi(v.Get("per_page"))
		if err != nil || o.Size < 1 || o.Size > 100 {
			return o, fmt.Errorf("page size must be between 1 and 100")
		}
	}
	switch o.Sort {
	case "", "newest", "oldest", "relevant", "title", "category", "impact", "source", "-title", "-category", "-impact", "-source":
	default:
		return o, fmt.Errorf("unknown sort order")
	}
	if len(o.Text) > 256 || len(strings.Fields(normalize(o.Text))) > 20 || len(o.Sources) > 12 {
		return o, fmt.Errorf("please shorten the search")
	}
	return o, nil
}

func (o Options) HasTag(tag string) bool { return slices.Contains(o.Tags, tag) }

type Result struct {
	Correction                           string
	Items                                []*models.Circular
	Total, Page, TotalPages              int
	Topics, Categories, Impacts, Sources map[string]int
}

func (o Options) HasSource(s string) bool {
	for _, source := range o.Sources {
		if source == s {
			return true
		}
	}
	return false
}

func (o Options) terms(words []string) query.Query {
	any := bleve.NewDisjunctionQuery()
	for _, field := range fields {
		if o.Metadata && (field.name == "body" || field.name == "points") {
			continue
		}
		if len(words) > 1 {
			p := bleve.NewPhraseQuery(words, field.name)
			p.SetBoost(field.weight)
			any.AddQuery(p)
		} else {
			t := bleve.NewTermQuery(words[0])
			t.SetField(field.name)
			t.SetBoost(field.weight)
			any.AddQuery(t)
		}
	}
	return any
}

// Numeric notice numbers must match adjacent tokens, even without quotes.
var referencePattern = regexp.MustCompile(`^(?:[0-9]{6,}-[0-9]+|[^[:space:]]*/[^[:space:]]*)$`)

// Limit completion to names. Short financial abbreviations and numeric
// references should not expand into unrelated terms.
var namePrefix = regexp.MustCompile(`^\p{L}{4,}$`)

func (o Options) textQuery() query.Query {
	all := bleve.NewConjunctionQuery()
	parts := strings.Split(o.Text, `"`)
	for i, p := range parts {
		words := strings.Fields(normalize(p))
		if len(words) == 0 {
			continue
		}
		if o.Exact || i%2 == 1 || referencePattern.MatchString(strings.TrimSpace(p)) {
			all.AddQuery(o.terms(words))
			continue
		}
		for j, word := range words {
			term := o.terms([]string{word})
			if i == len(parts)-1 && j == len(words)-1 && namePrefix.MatchString(word) {
				// Retain the higher weighted exact match for relevance ordering.
				alternatives := bleve.NewDisjunctionQuery(term)
				for _, field := range []string{"title", "stock"} {
					prefix := bleve.NewPrefixQuery(word)
					prefix.SetField(field)
					prefix.SetBoost(0.5)
					alternatives.AddQuery(prefix)
				}
				term = alternatives
			}
			all.AddQuery(term)
		}
		if len(words) > 1 && o.Sort == "relevant" {
			// A contiguous phrase should outrank scattered words.
			bonus := bleve.NewBooleanQuery()
			bonus.AddMust(all)
			bonus.AddShould(o.terms(words))
			all = bleve.NewConjunctionQuery(bonus)
		}
	}
	if len(strings.Fields(normalize(o.Text))) == 0 {
		return bleve.NewMatchNoneQuery()
	}
	return all
}

func (x *Index) filterAll() Result {
	r, _ := x.collect(context.Background(), Options{})
	return r
}

// Find returns a read-only page. Counts may be shared between requests.
func (x *Index) Find(ctx context.Context, o Options) (Result, error) {
	if o.Size < 1 || o.Size > 100 || o.Page < 1 || o.Page > 1000000 {
		return Result{}, fmt.Errorf("invalid page number or size")
	}
	r := x.browse
	if o.Text != "" || len(o.Tags) > 0 || o.Stock != "" || len(o.Sources) > 0 || o.Category != "" || o.Impact != "" || o.From != "" || o.To != "" || o.Sort != "" && o.Sort != "newest" {
		var err error
		r, err = x.collect(ctx, o)
		if err != nil {
			return Result{}, err
		}
	}
	r.TotalPages = (r.Total + o.Size - 1) / o.Size
	r.Page = o.Page
	if o.AnchorID != "" {
		if i := slices.IndexFunc(r.Items, func(c *models.Circular) bool { return c.CircularID == o.AnchorID }); i >= 0 {
			r.Page = i/o.Size + 1
		}
	}
	start := min(r.Total, (r.Page-1)*o.Size)
	r.Items = r.Items[start:min(start+o.Size, r.Total)]
	return r, nil
}

func (x *Index) collect(ctx context.Context, o Options) (Result, error) {
	r := Result{Topics: map[string]int{}, Categories: map[string]int{}, Impacts: map[string]int{}, Sources: map[string]int{}}
	candidates := x.docs
	if o.Text != "" && len(candidates) > 0 {
		req := bleve.NewSearchRequestOptions(o.textQuery(), len(candidates), 0, false)
		if o.Sort != "relevant" {
			req.Score = "none"
			req.SortBy(nil)
		} else {
			req.SortBy([]string{"-_score", "_id"})
		}
		hits, err := x.store.SearchInContext(ctx, req)
		if err != nil {
			return r, err
		}
		// Only retry a genuine text miss. Filters alone must never change the spelling.
		if len(hits.Hits) == 0 && !o.Exact {
			if corrected := x.correction(o.Text); corrected != "" {
				o.Text = corrected
				req.Query = o.textQuery()
				hits, err = x.store.SearchInContext(ctx, req)
				if err != nil {
					return r, err
				}
				if len(hits.Hits) > 0 {
					r.Correction = corrected
				}
			}
		}
		candidates = make([]*models.Circular, 0, len(hits.Hits))
		for _, hit := range hits.Hits {
			doc := x.byID[hit.ID]
			if doc == nil {
				return r, fmt.Errorf("unknown document ID %q", hit.ID)
			}
			candidates = append(candidates, doc)
		}
	}
	// Count alternatives with the other filters applied, before cutting the page.
	for i, c := range candidates {
		if i%512 == 0 && ctx.Err() != nil {
			return r, ctx.Err()
		}
		if o.From != "" || o.To != "" {
			d := c.Date.Format(time.DateOnly)
			if d < o.From || o.To != "" && d > o.To {
				continue
			}
		}
		if o.Stock != "" && !slices.ContainsFunc(c.Stocks, func(s string) bool { return strings.EqualFold(s, o.Stock) }) {
			continue
		}
		source := len(o.Sources) == 0 || o.HasSource(c.Source)
		cat := o.Category == "" || o.Category == c.Category
		impact := o.Impact == "" || o.Impact == c.Impact
		// Additional tags narrow the current set, unlike alternative sources.
		tag := !slices.ContainsFunc(o.Tags, func(t string) bool { return !has(c.Tags, t) })
		if cat && impact && tag {
			r.Sources[c.Source]++
		}
		if !source {
			continue
		}
		if cat && impact && tag {
			for _, t := range c.Tags {
				r.Topics[slug(t)]++
			}
		}
		if !tag {
			continue
		}
		if impact {
			r.Categories[c.Category]++
		}
		if cat {
			r.Impacts[c.Impact]++
		}
		if cat && impact {
			r.Items = append(r.Items, c)
		}
	}
	if o.Sort != "relevant" || o.Text == "" {
		key := strings.TrimPrefix(o.Sort, "-")
		if o.Text != "" || key != "" && key != "newest" {
			sort.Slice(r.Items, func(i, j int) bool {
				a, b := r.Items[i], r.Items[j]
				if strings.HasPrefix(o.Sort, "-") {
					a, b = b, a
				}
				switch key {
				case "title":
					if a.Title != b.Title {
						return a.Title < b.Title
					}
				case "source":
					if a.Source != b.Source {
						return a.Source < b.Source
					}
				case "category":
					if a.Category != b.Category {
						return a.Category < b.Category
					}
				case "impact":
					if a.Impact != b.Impact {
						return strings.Index("low medium high", a.Impact) < strings.Index("low medium high", b.Impact)
					}
				}
				if a.Date.Equal(b.Date.Time) {
					return a.CircularID < b.CircularID
				}
				if key == "oldest" {
					return a.Date.Before(b.Date.Time)
				}
				return a.Date.After(b.Date.Time)
			})
		}
	}
	r.Total = len(r.Items)

	return r, nil
}

func slug(t string) string { return strings.ReplaceAll(strings.ToLower(t), " ", "-") }

func has(tags []string, t string) bool {
	for _, v := range tags {
		if slug(v) == t {
			return true
		}
	}
	return false
}

// MatchingField retains line breaks so the register can show the matching paragraph.
func MatchingField(c *models.Circular, o Options) (string, string) {
	if o.Text == "" {
		return "", ""
	}
	needle := strings.Trim(o.Text, `" `)
	fields := []string{c.Title, c.Description, c.CircularNo, c.ISIN, c.DocumentCode(), c.CircularID, strings.Join(c.Stocks, ", "), strings.Join(c.Tags, ", ")}
	if !o.Metadata {
		fields = append(fields, c.RawContent)
	}
	for _, term := range append([]string{needle}, strings.Fields(needle)...) {
		if term == "" {
			continue
		}
		for _, field := range fields {
			if strings.Contains(strings.ToLower(strings.Join(strings.Fields(field), " ")), strings.ToLower(term)) {
				return field, term
			}
		}
	}
	return "", ""
}

// Excerpt returns plain text for API clients.
func Excerpt(c *models.Circular, o Options) string {
	field, term := MatchingField(c, o)
	if term == "" {
		return ""
	}
	text := strings.Join(strings.Fields(field), " ")
	i := strings.Index(strings.ToLower(text), strings.ToLower(term))
	runes := []rune(text)
	pos := len([]rune(text[:min(i, len(text))]))
	start := max(0, pos-60)
	end := min(len(runes), pos+len([]rune(term))+100)
	return string(runes[start:end])
}
