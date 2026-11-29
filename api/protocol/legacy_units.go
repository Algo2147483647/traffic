package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Decode saved metric fields in the units specified by the old key. Never
// rename map identifiers or inspect opaque algorithm parameters.
func migrateUnits(data []byte, dst any) ([]byte, error) {
	legacy := false
	for _, suffix := range []string{"_m\"", "_m2\"", "_kmh\"", "_ms\"", "_us\""} {
		if bytes.Contains(data, []byte(suffix)) {
			legacy = true
			break
		}
	}
	if !legacy {
		return data, nil
	}
	var value any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&value); err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(data[d.InputOffset():])) > 0 {
		return nil, fmt.Errorf("expected one JSON value")
	}
	if err := convertUnits(reflect.TypeOf(dst), value); err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

func convertUnits(t reflect.Type, v any) error {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch node := v.(type) {
	case map[string]any:
		if t.Kind() == reflect.Map {
			for _, item := range node {
				if err := convertUnits(t.Elem(), item); err != nil {
					return err
				}
			}
			return nil
		}
		if t.Kind() != reflect.Struct {
			return nil
		}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			key := strings.Split(f.Tag.Get("json"), ",")[0]
			if !f.IsExported() || key == "-" {
				continue
			}
			if f.Anonymous && key == "" {
				if err := convertUnits(f.Type, node); err != nil {
					return err
				}
				continue
			}
			if key == "" {
				key = f.Name
			}
			if old, divisor, ok := strings.Cut(f.Tag.Get("legacy"), ","); ok {
				if item, present := node[old]; present {
					if _, duplicate := node[key]; duplicate {
						return fmt.Errorf("conflicting fields %s and %s", old, key)
					}
					if divisor != "1" {
						number, ok := item.(json.Number)
						if !ok {
							return fmt.Errorf("%s requires a number", old)
						}
						n, err := number.Float64()
						if err != nil {
							return err
						}
						scale, err := strconv.ParseFloat(divisor, 64)
						if err != nil {
							return err
						}
						item = n / scale
					}
					node[key] = item
					delete(node, old)
				}
			}
			if item, ok := node[key]; ok {
				if err := convertUnits(f.Type, item); err != nil {
					return err
				}
			}
		}
	case []any:
		if t.Kind() == reflect.Array || t.Kind() == reflect.Slice {
			for _, item := range node {
				if err := convertUnits(t.Elem(), item); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
