package frontend

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// Handler selects a complete bundle on each request. Never mix missing external
// assets with an older embedded version.
func Handler(embedded fs.FS, directories ...string) http.Handler {
	bundled, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic(err)
	}
	directory := ""
	if len(directories) > 0 {
		directory = directories[0]
	}
	if directory == "" {
		executable, err := os.Executable()
		if err == nil {
			directory = filepath.Join(filepath.Dir(executable), "frontend")
		}
	}
	fallback := http.FileServer(http.FS(bundled))
	external := http.FileServer(http.Dir(directory))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if info, err := os.Stat(filepath.Join(directory, "index.html")); directory != "" && err == nil && info.Mode().IsRegular() {
			external.ServeHTTP(w, r)
			return
		}
		fallback.ServeHTTP(w, r)
	})
}
