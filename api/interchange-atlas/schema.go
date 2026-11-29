package main

import (
	"encoding/json"
	"reflect"
	"strings"
	contract "traffic/core/infrastructure/road/interchange"
	"traffic/core/utils/maths"
)

// Wire types use JSON names, flatten embedded structs and exclude runtime-only fields.
type wireType struct {
	Type    string      `json:"type"`
	Fields  []wireField `json:"fields,omitempty"`
	Element *wireType   `json:"element,omitempty"`
}
type wireField struct {
	Name     string   `json:"name"`
	Optional bool     `json:"optional,omitempty"`
	Schema   wireType `json:"schema"`
}

func describe(t reflect.Type) wireType {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == reflect.TypeOf(maths.Vec3{}) {
		return wireType{Type: "vec3", Element: &wireType{Type: "float64"}}
	}
	if t == reflect.TypeOf(json.RawMessage{}) {
		return wireType{Type: "JSON"}
	}
	switch t.Kind() {
	case reflect.Slice, reflect.Array, reflect.Map:
		item := describe(t.Elem())
		kind := "array"
		if t.Kind() == reflect.Map {
			kind = "map"
		}
		return wireType{Type: kind, Element: &item}
	case reflect.Struct:
		result := wireType{Type: t.Name()}
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			tag := strings.Split(f.Tag.Get("json"), ",")
			if !f.IsExported() || tag[0] == "-" {
				continue
			}
			child := describe(f.Type)
			if f.Anonymous && tag[0] == "" {
				result.Fields = append(result.Fields, child.Fields...)
				continue
			}
			name := tag[0]
			if name == "" {
				name = f.Name
			}
			result.Fields = append(result.Fields, wireField{Name: name, Optional: strings.Contains(f.Tag.Get("json"), ",omitempty"), Schema: child})
		}
		return result
	}
	return wireType{Type: t.Kind().String()}
}
func contractSchema() map[string]wireType {
	return map[string]wireType{"input": describe(reflect.TypeOf(contract.Input{})), "output": describe(reflect.TypeOf(contract.Result{}))}
}
