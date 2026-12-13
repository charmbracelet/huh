package huh

import (
	"strings"
	"testing"
)

func TestSelectReplacingOptions(t *testing.T) {
	value := "c"
	field := NewSelect[string]().Options(NewOptions("a", "b", "c")...).Value(&value).Inline(true)
	field.Options(NewOptions("x", "y")...)
	if got := field.View(); !strings.Contains(got, "y") {
		t.Errorf("view should contain the clamped selection y, got %q", got)
	}
	if value != "y" {
		t.Errorf("bound value = %q, want y", value)
	}

	field.Options(NewOptions("y", "z")...)
	if field.selected != 0 || value != "y" {
		t.Errorf("existing value was not preserved: index=%d, value=%q", field.selected, value)
	}
}
