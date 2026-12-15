package main

import (
	"strings"
	"unicode"

	"github.com/rhnvrm/exchange-circulars/internal/search"
)

// Use the same name in the reader and in the register's subscription panel.
func feedTitle(o search.Options) string {
	var labels []string
	if o.Text != "" {
		labels = append(labels, "“"+o.Text+"”")
	}
	if len(o.Sources) > 0 {
		labels = append(labels, strings.ToUpper(strings.Join(o.Sources, ", ")))
	}
	if o.Stock != "" {
		labels = append(labels, strings.ToUpper(o.Stock))
	}
	for _, tag := range o.Tags {
		labels = append(labels, feedLabel(tag))
	}
	if o.Category != "" {
		labels = append(labels, feedLabel(o.Category)+" category")
	}
	if o.Impact != "" {
		labels = append(labels, feedLabel(o.Impact)+" impact")
	}
	if o.From != "" {
		labels = append(labels, "From "+o.From)
	}
	if o.To != "" {
		labels = append(labels, "Through "+o.To)
	}
	if o.Exact {
		labels = append(labels, "Exact phrase")
	}
	if o.Metadata {
		labels = append(labels, "Exclude body")
	}
	if len(labels) == 0 {
		return "Exchange Circulars"
	}
	return strings.Join(labels, " · ") + " | Exchange Circulars"
}

func feedLabel(slug string) string {
	words := strings.Fields(strings.ReplaceAll(slug, "-", " "))
	for i, w := range words {
		switch w {
		case "asm", "esm", "gsm", "etf", "ipo", "kyc", "sip", "sebi", "nse", "bse", "rbi", "amc", "mf", "isin", "nav", "mcx", "ncd":
			words[i] = strings.ToUpper(w)
		default:
			runes := []rune(w)
			runes[0] = unicode.ToUpper(runes[0])
			words[i] = string(runes)
		}
	}
	return strings.Join(words, " ")
}
