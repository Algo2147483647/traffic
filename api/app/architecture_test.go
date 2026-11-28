package app

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// This guard prevents reintroducing static->runtime and executor->world dependencies.
func TestDependencyBoundaries(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(filepath.Join(root, "core"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		f, e := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if e != nil {
			return e
		}
		for _, i := range f.Imports {
			imp, _ := strconv.Unquote(i.Path.Value)
			switch imp {
			case "encoding/json", "os", "os/exec", "net/http", "flag":
				t.Errorf("core contains outer protocol or I/O dependency: %s -> %s", rel, imp)
			}
			if strings.HasPrefix(imp, "traffic/api") || strings.HasPrefix(imp, "traffic/desktop") || strings.HasPrefix(imp, "traffic/experiments") {
				t.Errorf("core must not import outer layer: %s -> %s", rel, imp)
			}
			if strings.HasPrefix(rel, "core/infrastructure/road/") && (strings.Contains(imp, "/metro") || strings.Contains(imp, "/communications")) {
				t.Errorf("road depends on another facility: %s -> %s", rel, imp)
			}
			if strings.HasPrefix(rel, "core/infrastructure/road/signals/") && (imp == "traffic/core/infrastructure/road" || strings.Contains(imp, "/road/geometry")) {
				t.Errorf("signals must not own road geometry: %s", imp)
			}
			if strings.HasPrefix(rel, "core/infrastructure/road/geometry/") && strings.Contains(imp, "/signals") {
				t.Errorf("geometry must not depend on phases: %s", imp)
			}
			runtime := strings.Contains(imp, "_scheduling") || strings.HasPrefix(imp, "traffic/core/simulation") || strings.HasPrefix(imp, "traffic/api/server") || strings.HasPrefix(imp, "traffic/api/app")
			if (strings.HasPrefix(rel, "core/infrastructure/") || strings.HasPrefix(rel, "core/operations/") || strings.HasPrefix(rel, "core/algorithms/")) && runtime {
				t.Errorf("%s imports higher layer %s", rel, imp)
			}
			if strings.HasPrefix(rel, "core/road_scheduling/") && (strings.Contains(imp, "metro_scheduling") || strings.Contains(imp, "core/simulation")) {
				t.Errorf("road executor owns another runtime: %s", imp)
			}
			if strings.HasPrefix(rel, "core/metro_scheduling/") && (strings.Contains(imp, "road_scheduling") || strings.Contains(imp, "core/simulation")) {
				t.Errorf("metro executor owns another runtime: %s", imp)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
