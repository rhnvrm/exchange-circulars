package main

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/rhnvrm/exchange-circulars/internal/templates"
)

func pageLinks(page, last int, link func(int) string) []directoryLink {
	if last < 2 {
		return nil
	}
	var pages []directoryLink
	previous := 0
	for _, n := range []int{1, page - 1, page, page + 1, last} {
		if n <= previous || n > last {
			continue
		}
		if n > previous+1 {
			pages = append(pages, directoryLink{Disabled: true})
		}
		pages = append(pages, directoryLink{Label: strconv.Itoa(n), URL: link(n), Selected: n == page})
		previous = n
	}
	return pages
}

func missingPage(w http.ResponseWriter, r *http.Request, renderer *templates.Renderer) {
	if !strings.Contains(r.Header.Get("Accept"), "text/html") || r.Header.Get("X-Register") == "1" {
		http.NotFound(w, r)
		return
	}
	renderPageError(w, renderer, 404, "Check the address or search the archive for the notice.")
}

func renderPageError(w http.ResponseWriter, renderer *templates.Renderer, code int, message string) {
	title := http.StatusText(code)
	switch code {
	case 404:
		title = "Page not found"
	case 400:
		title = "Check your search"
	case 503:
		title = "Search temporarily unavailable"
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := renderer.Render(w, "page-error", map[string]any{"Title": title, "Code": code, "Message": message}); err != nil {
		log.Print(err)
	}
}
