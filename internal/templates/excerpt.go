package templates

import (
	"strings"

	"github.com/rhnvrm/exchange-circulars/internal/models"
	"github.com/rhnvrm/exchange-circulars/internal/search"
)

// Keep the matching line intact, without adjacent Markdown headings or bullets.
func previewExcerpt(c *models.Circular, o search.Options) string {
	text, term := search.MatchingField(c, o)
	if term == "" {
		return ""
	}
	for _, line := range strings.Split(text, "\n") {
		if !strings.Contains(strings.ToLower(line), strings.ToLower(term)) {
			continue
		}
		line = strings.TrimLeft(strings.TrimSpace(line), "#> ")
		line = strings.TrimPrefix(strings.TrimPrefix(line, "- "), "* ")
		line = strings.ReplaceAll(line, "**", "")
		return excerptLine(line, term)
	}
	return excerptLine(strings.Join(strings.Fields(text), " "), term)
}

func excerptLine(line, term string) string {
	words := strings.Fields(line)
	normalized := strings.ToLower(strings.Join(words, " "))
	pos := strings.Index(normalized, strings.ToLower(term))
	if pos < 0 {
		return ""
	}
	i := strings.Count(normalized[:pos], " ")
	n := len(strings.Fields(term))
	start, end := max(0, i-12), min(len(words), i+n+28)
	out := strings.Join(words[start:end], " ")
	if start > 0 {
		out = "… " + out
	}
	if end < len(words) {
		out += " …"
	}
	return out
}
