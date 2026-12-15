package templates

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rhnvrm/exchange-circulars/internal/models"
	"github.com/rhnvrm/exchange-circulars/internal/search"
)

func TestSearchMCXSourceOption(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"", "mcx", "nse"} {
		t.Run("source="+source, func(t *testing.T) {
			response := httptest.NewRecorder()
			data := map[string]any{"Filter": search.Options{Sources: []string{source}}, "Result": search.Result{}, "Sources": []string{"mcx"}}
			if err := renderer.Render(response, "register", data); err != nil {
				t.Fatal(err)
			}
			option := `name="source" value="mcx" `
			if source == "mcx" {
				option += "checked"
			}
			option += "> MCX"
			if !strings.Contains(response.Body.String(), option) {
				t.Fatalf("missing expected MCX source option %q", option)
			}
		})
	}
}

func TestPreviewExcerpt(t *testing.T) {
	c := &models.Circular{RawContent: "## Key points\n- Earlier criteria.\n- **Margin** capped at 100%.\n- Next item."}
	o := search.Options{Text: "margin"}
	if got := previewExcerpt(c, o); got != "Margin capped at 100%." {
		t.Errorf("unexpected excerpt %q", got)
	}
	c.RawContent = strings.Repeat("₹100 ", 20) + "margin " + strings.Repeat("applicable ", 30)
	want := "… " + strings.Repeat("₹100 ", 12) + "margin " + strings.Repeat("applicable ", 28) + "…"
	if got := previewExcerpt(c, o); got != want {
		t.Errorf("truncated excerpt %q", got)
	}
	o.Metadata = true
	if got := previewExcerpt(c, o); got != "" {
		t.Errorf("unexpected body match %q", got)
	}
}
