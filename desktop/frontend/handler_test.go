package frontend

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestExternalAndFallback(t *testing.T) {
	dir := t.TempDir()
	embedded := fstest.MapFS{
		"dist/index.html": {Data: []byte("embedded")},
		"dist/old.js":     {Data: []byte("old")},
	}
	handler := Handler(embedded, dir)
	check := func(url, want string, code int) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		if w.Code != code || (want != "" && w.Body.String() != want) {
			t.Fatalf("%s: status=%d body=%q", url, w.Code, w.Body.String())
		}
		if code == 200 && w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("stale cache possible")
		}
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check("/", "embedded", 200)
	write("index.html", "external")
	write("app.js", "first")
	check("/", "external", 200)
	check("/app.js", "first", 200)
	write("app.js", "newer")
	check("/app.js", "newer", 200)
	check("/old.js", "", 404)
	if err := os.Remove(filepath.Join(dir, "index.html")); err != nil {
		t.Fatal(err)
	}
	check("/", "embedded", 200)
	check("/old.js", "old", 200)
}
