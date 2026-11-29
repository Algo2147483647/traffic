package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func Decode(r io.Reader, v any) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	return DecodeBytes(data, v)
}
func DecodeBytes(data []byte, v any) error {
	data, err := migrateUnits(data, v)
	if err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(data))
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

type Result json.RawMessage

func (r Result) Read(v any) error { return DecodeBytes(r, v) }
