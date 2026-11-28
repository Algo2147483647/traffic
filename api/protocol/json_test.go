package api

import (
	"strings"
	"testing"
)

func TestDecodeSingleStrictValue(t *testing.T) {
	for _, body := range []string{`{"value":1} {"value":2}`, `{"unknown":1}`, `{"value":1} garbage`} {
		var v struct {
			Value int `json:"value"`
		}
		if Decode(strings.NewReader(body), &v) == nil {
			t.Fatalf("accepted %s", body)
		}
	}
	var v struct {
		Value int `json:"value"`
	}
	if err := Decode(strings.NewReader(`{"value":1}`), &v); err != nil || v.Value != 1 {
		t.Fatal(err, v)
	}
}
