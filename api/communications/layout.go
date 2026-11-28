package communications

import (
	"bytes"
	"fmt"
	"os"
	api "traffic/api/protocol"
	domain "traffic/core/infrastructure/communications"
)

type Layout = domain.Layout

func Load(path string) (*Layout, error) {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}
	return DecodeLayout(b)
}
func DecodeLayout(b []byte) (*Layout, error) {
	var l Layout
	if e := api.Decode(bytes.NewReader(b), &l); e != nil {
		return nil, e
	}
	if l.Schema != 1 || l.CoordinateSystem != "local-meters-x-east-y-south-z-up" {
		return nil, fmt.Errorf("unsupported radio schema or coordinate system")
	}
	if e := l.Validate(); e != nil {
		return nil, e
	}
	return &l, nil
}
