package huh

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestMultiSelectFilteringStartsInFilterMode(t *testing.T) {
	var v []string
	m := NewMultiSelect[string]().
		Options(NewOptions("one", "two")...).
		Value(&v).
		Filtering(true)
	m.WithKeyMap(NewDefaultKeyMap())
	m.Focus()

	// Esc must leave filter mode without the user pressing "/" first.
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEscape}))
	if m.GetFiltering() {
		t.Fatalf("GetFiltering() = true after Esc, want false")
	}

	// The cursor keys have to work again once filter mode is left, and
	// toggling must select the option under the cursor.
	m.Update(tea.KeyPressMsg(tea.Key{Text: "j", Code: 'j', ShiftedCode: 'j'}))
	m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeySpace, Text: " "}))
	if len(v) != 1 || v[0] != "two" {
		t.Fatalf("value = %v after Esc, j and space, want [two]", v)
	}
}

func TestMultiSelectWithKeyMapPreservesDisabledFilter(t *testing.T) {
	k := NewDefaultKeyMap()
	k.MultiSelect.Filter.SetEnabled(false)

	m := NewMultiSelect[string]().Options(NewOptions("one", "two")...)
	NewForm(NewGroup(m)).WithKeyMap(k)
	m.Focus()

	m.Update(tea.KeyPressMsg(tea.Key{Text: "/", Code: '/', ShiftedCode: '/'}))
	if m.GetFiltering() {
		t.Fatalf("GetFiltering() = true after / with Filter disabled, want false")
	}
}
