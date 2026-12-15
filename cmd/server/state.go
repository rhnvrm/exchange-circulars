package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/rhnvrm/exchange-circulars/internal/content"
	"github.com/rhnvrm/exchange-circulars/internal/models"
	"github.com/rhnvrm/exchange-circulars/internal/render"
	"github.com/rhnvrm/exchange-circulars/internal/search"
)

type appState struct {
	search       *search.Index
	index        *content.SiteIndex
	circularByID map[string]*models.Circular
	allCirculars []*models.Circular
	tags         taxonomyView
	stocks       taxonomyView
}

func buildAppState(contentPath string, markdown *render.Markdown) (*appState, error) {
	loader := content.NewLoader(contentPath)
	builder := content.NewBuilder(contentPath, loader)
	idx, err := builder.Build()
	if err != nil {
		return nil, err
	}

	circularByID := make(map[string]*models.Circular, len(idx.All))
	allCirculars := make([]*models.Circular, 0, len(idx.All))

	for _, summary := range idx.All {
		circular, err := loader.LoadFull(summary.FilePath)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", summary.CircularID, err)
		}
		if circular.RawContent != "" {
			extractSections(circular)
			circular.HTMLContent = markdown.Render(circular.RawContent)
		}
		circularByID[circular.CircularID] = circular
		allCirculars = append(allCirculars, circular)
	}

	return &appState{
		index:        idx,
		circularByID: circularByID,
		allCirculars: allCirculars,
		tags:         buildTaxonomyView(idx.GetTagStats()),
		stocks:       buildTaxonomyView(idx.GetStockStats()),
	}, nil
}

func extractSections(c *models.Circular) {
	var section *[]string
	for line := range strings.SplitSeq(c.RawContent, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			section = nil
			switch strings.ToLower(strings.Trim(line, "# :*")) {
			case "key points":
				section = &c.KeyPoints
			case "important dates":
				section = &c.ImportantDates
			}
			continue
		}
		if section == nil || line == "" || len(*section) >= 5 {
			continue
		}
		line = strings.TrimSpace(strings.TrimLeft(line, "-*• "))
		line = strings.ReplaceAll(line, "**", "")
		if line != "" && line != "N/A" && line != "None" {
			*section = append(*section, line)
		}
	}
}

// Prefer matching symbols and specific topics over broad labels.
func (s *appState) related(c *models.Circular) []*models.Circular {
	scores := map[string]int{}
	add := func(list []*models.CircularSummary, weight int) {
		for _, other := range list[:min(len(list), 40)] {
			if other.CircularID != c.CircularID {
				scores[other.CircularID] += weight
			}
		}
	}
	for _, symbol := range c.Stocks {
		add(s.index.ByStock[strings.ToLower(symbol)], 10)
	}
	for _, tag := range c.Tags {
		list := s.index.ByTag[strings.ReplaceAll(strings.ToLower(tag), " ", "-")]
		if len(list) < 1000 {
			add(list, 1)
		}
	}
	var items []*models.Circular
	for id := range scores {
		items = append(items, s.circularByID[id])
	}
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if scores[a.CircularID] != scores[b.CircularID] {
			return scores[a.CircularID] > scores[b.CircularID]
		}
		if a.Date.Equal(b.Date.Time) {
			return a.CircularID < b.CircularID
		}
		return a.Date.After(b.Date.Time)
	})
	return items[:min(3, len(items))]
}
