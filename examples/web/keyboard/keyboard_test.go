package keyboard_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/will-wow/typed-htmx-go/examples/web/keyboard"
)

func TestDemo(t *testing.T) {
	tests := []struct {
		name string
		gom  bool
		path string
	}{
		{name: "templ", gom: false, path: "/examples/templ/keyboard/doit/"},
		{name: "gomponents", gom: true, path: "/examples/gomponents/keyboard/doit/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			w := httptest.NewRecorder()

			keyboard.NewHandler(tt.gom).ServeHTTP(w, req)

			doc, err := goquery.NewDocumentFromReader(w.Body)
			if err != nil {
				t.Fatal(err)
			}

			button := doc.Find("button")
			if got := button.AttrOr("hx-post", ""); got != tt.path {
				t.Errorf("expected hx-post %q got %q", tt.path, got)
			}
			if got := strings.TrimSpace(button.Text()); got != "Do It! (alt-shift-D)" {
				t.Errorf("unexpected button text %q", got)
			}
			if code := doc.Find("pre code").Text(); !strings.Contains(code, "hx.TriggerExtended") {
				t.Errorf("expected example source got %q", code)
			}
		})
	}
}
