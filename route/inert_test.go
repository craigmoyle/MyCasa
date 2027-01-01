package route

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

// A file from the box opened in the browser is served from the dashboard's own origin: nothing in it may run there.
func TestServedFilesCannotRunScript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "page.html")
	if err := os.WriteFile(path, []byte("<script>alert(document.cookie)</script>"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, route := range []string{"/v1/file", "/v1/image", "/v1/batch"} {
		query := "?path=" + url.QueryEscape(path)
		if route == "/v1/batch" {
			query = "?files=" + url.QueryEscape(path)
		}
		req := httptest.NewRequest(http.MethodGet, route+query, nil)
		req.RemoteAddr = "127.0.0.1:5000"
		rec := httptest.NewRecorder()
		InitV1Router().ServeHTTP(rec, req)

		if got := rec.Header().Get("Content-Security-Policy"); got != inertPolicy {
			t.Errorf("%s: Content-Security-Policy %q", route, got)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options %q", route, got)
		}
	}
}
