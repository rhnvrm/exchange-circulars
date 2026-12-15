package templates

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"

	"github.com/rhnvrm/exchange-circulars/config"
)

//go:embed *.html
var templateFS embed.FS

// Renderer handles template rendering
type Renderer struct {
	templates *template.Template
}

// NewRenderer creates a new template renderer
func NewRenderer() (*Renderer, error) {
	type choiceGroup struct {
		Label   string
		Curated bool
		Tags    []string
	}
	type choice struct{ Key, Label string }
	columns := []choice{{"date", "Date"}, {"source", "Source"}, {"title", "Circular"}, {"category", "Category"}, {"impact", "Impact"}}
	orders := []choice{{"oldest", "Oldest"}, {"relevant", "Relevant"}}
	for _, c := range columns[1:] {
		orders = append(orders, choice{c.Key, c.Label + " ↑"}, choice{"-" + c.Key, c.Label + " ↓"})
	}
	slug := func(s string) string { return strings.ReplaceAll(strings.ToLower(s), " ", "-") }
	funcs := template.FuncMap{
		"tagGroups": func(tags []string) []choiceGroup {
			groups := []choiceGroup{{Label: "Topics", Curated: true}, {Label: "Tags"}}
			seen := map[string]bool{}
			for _, tag := range tags {
				key := slug(tag)
				if key == "" || seen[key] {
					continue
				}
				seen[key] = true
				i := 1
				if config.IsTopic(key) {
					i = 0
				}
				groups[i].Tags = append(groups[i].Tags, key)
			}
			return groups
		},
		"columns": func() []choice { return columns },
		"orders":  func() []choice { return orders },
		"impacts": func() []string { return []string{"high", "medium", "low"} },
		"excerpt": previewExcerpt,
		"slug":    slug,
		"venue": func(s string) string {
			if s == "indiainx" {
				return "India INX"
			}
			return strings.ToUpper(s)
		},
		"topic": func(s string) string {
			words := strings.Fields(strings.NewReplacer("-", " ", "_", " ").Replace(s))
			for i, w := range words {
				switch w {
				case "ipo", "sip", "asm", "gsm", "esm", "amc", "etf", "isin", "kyc", "nse", "bse", "sebi", "rbi", "mcx", "fatf", "aml", "cft", "dprk", "nav", "mf", "ncd", "ucc":
					words[i] = strings.ToUpper(w)
				default:
					if i == 0 {
						words[i] = strings.Title(w)
					}
				}
			}
			return strings.Join(words, " ")
		},
		"formatDate": func(t time.Time) string {
			return t.Format("02/01/06")
		},
		"formatDateTime": func(t time.Time) string {
			return t.Format("2006-01-02T15:04:05Z07:00")
		},
		"formatDateLong": func(t time.Time) string {
			return t.Format("January 2, 2006")
		},
		"formatDay": func(t time.Time) string {
			return t.Format("02")
		},
		"formatMonth": func(t time.Time) string {
			return strings.ToUpper(t.Format("Jan"))
		},
		"formatYear": func(t time.Time) string {
			return t.Format("06")
		},
		"upper": strings.ToUpper,
		"lower": strings.ToLower,
		"title": strings.Title,
		"truncate": func(s string, length int) string {
			if len(s) <= length {
				return s
			}
			return s[:length] + "..."
		},
		"slice": func(items []string, start, end int) []string {
			if len(items) == 0 {
				return items
			}
			if start >= len(items) {
				return []string{}
			}
			if end > len(items) {
				end = len(items)
			}
			return items[start:end]
		},
		"safeHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
		"add": func(a, b int) int {
			return a + b
		},
		"sub": func(a, b int) int {
			return a - b
		},
		"gt": func(a, b int) bool {
			return a > b
		},
		"lt": func(a, b int) bool {
			return a < b
		},
		"len": func(items []string) int {
			return len(items)
		},
		"hasSuffix": func(s, suffix string) bool {
			return strings.HasSuffix(s, suffix)
		},
	}

	tmpl, err := template.New("").Funcs(funcs).ParseFS(templateFS, "*.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse templates: %w", err)
	}

	return &Renderer{
		templates: tmpl,
	}, nil
}

// Render renders a template with the given data
func (r *Renderer) Render(w http.ResponseWriter, name string, data interface{}) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := r.templates.ExecuteTemplate(w, name, data); err != nil {
		return fmt.Errorf("failed to render template %s: %w", name, err)
	}

	return nil
}
