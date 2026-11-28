package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func Decode(r io.Reader, v any) error {
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var x any
	if d.Decode(&x) != io.EOF {
		return fmt.Errorf("expected exactly one JSON value")
	}
	return nil
}
func DecodeBytes(b []byte, v any) error { return Decode(bytes.NewReader(b), v) }

type Result json.RawMessage

func (r Result) Read(v any) error { return DecodeBytes(r, v) }
