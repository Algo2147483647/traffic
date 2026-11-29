package algorithms

import (
	protocol "traffic/api/protocol"

	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	external "traffic/api/protocol/external"
)

type Manifest = external.Manifest

func LoadDirectory(dir string) error {
	files := []string{}
	e := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && path == dir {
				return nil
			}
			return err
		}
		if d.IsDir() {
			if d.Name() == "dispatch" || d.Name() == "__pycache__" {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) == ".json" {
			files = append(files, path)
		}
		return nil
	})
	if e != nil {
		return e
	}
	for _, f := range files {
		b, e := os.ReadFile(f)
		if e != nil {
			return e
		}
		var m Manifest
		if e = protocol.DecodeBytes(b, &m); e != nil {
			return e
		}
		if m.Directory == "" {
			m.Directory = "."
		}
		if !filepath.IsAbs(m.Directory) {
			m.Directory = filepath.Join(filepath.Dir(f), m.Directory)
		}
		if e = RegisterProcess(m); e != nil {
			return fmt.Errorf("%s: %w", f, e)
		}
	}
	return nil
}
