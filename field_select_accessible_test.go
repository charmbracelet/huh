package huh

import (
	"io"
	"strings"
	"testing"
)

func TestAccessibleSelectWithoutOptions(t *testing.T) {
	value := "unchanged"
	for name, field := range map[string]*Select[string]{
		"unbound": NewSelect[string](),
		"bound":   NewSelect[string]().Value(&value),
	} {
		t.Run(name, func(t *testing.T) {
			if err := field.RunAccessible(io.Discard, strings.NewReader("")); err == nil {
				t.Fatal("expected an error when there are no options")
			}
		})
	}
	if value != "unchanged" {
		t.Fatalf("bound value changed to %q", value)
	}
}
