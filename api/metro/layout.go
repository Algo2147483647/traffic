package metro

import (
	"encoding/json"
	"fmt"
	"os"
	"traffic/api/protocol/config"
	domain "traffic/core/infrastructure/metro"
)

type Layout = domain.Layout

func LoadLayout(path string) (*Layout, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	return DecodeLayout(b)
}

func DecodeLayout(b []byte) (*Layout, error) {
	var e error
	var l Layout
	if e = json.Unmarshal(b, &l); e != nil {
		return nil, e
	}
	l.Defaults, e = config.NormalizeMetroConfig(l.Defaults)
	if e != nil {
		return nil, e
	}
	for _, line := range l.Lines {
		for _, points := range [][]domain.Point{line.Route, line.ReverseRoute, line.Stations} {
			for _, p := range points {
				if !p.Finite() {
					return nil, fmt.Errorf("line %d: nonfinite XYZ", line.ID)
				}
			}
		}
	}
	if e = l.Validate(); e != nil {
		return nil, e
	}
	return &l, nil
}
