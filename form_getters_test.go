package huh

import "testing"

func TestFormGetIntFromInput(t *testing.T) {
	f := &Form{results: map[string]any{
		"int": 42, "text": "  -12 ", "invalid": "12x",
		"overflow": "9999999999999999999999999999999999999",
	}}
	for key, want := range map[string]int{
		"int": 42, "text": -12, "invalid": 0, "overflow": 0, "missing": 0,
	} {
		if got := f.GetInt(key); got != want {
			t.Errorf("GetInt(%q) = %d, want %d", key, got, want)
		}
	}
}

func TestFormGetBoolFromInput(t *testing.T) {
	f := &Form{results: map[string]any{
		"bool": true, "text": " TRUE ", "false": "false", "invalid": "not a boolean",
	}}
	for key, want := range map[string]bool{
		"bool": true, "text": true, "false": false, "invalid": false, "missing": false,
	} {
		if got := f.GetBool(key); got != want {
			t.Errorf("GetBool(%q) = %t, want %t", key, got, want)
		}
	}
}
