package huh

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSelectFilteringStartsInFilterMode(t *testing.T) {
	var v string
	s := NewSelect[string]().
		Options(NewOptions("one", "two")...).
		Value(&v).
		Filtering(true)
	s.WithKeyMap(NewDefaultKeyMap())
	s.Focus()

	// Esc must leave filter mode without the user pressing "/" first.
	s.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEscape}))
	if s.GetFiltering() {
		t.Fatalf("GetFiltering() = true after Esc, want false")
	}

	// The cursor keys have to work again once filter mode is left.
	s.Update(tea.KeyPressMsg(tea.Key{Text: "j", Code: 'j', ShiftedCode: 'j'}))
	if got, want := s.GetValue(), "two"; got != want {
		t.Fatalf("GetValue() = %q after Esc and j, want %q", got, want)
	}
}

func TestSelectWithKeyMapPreservesDisabledFilter(t *testing.T) {
	k := NewDefaultKeyMap()
	k.Select.Filter.SetEnabled(false)

	s := NewSelect[string]().Options(NewOptions("one", "two")...)
	NewForm(NewGroup(s)).WithKeyMap(k)
	s.Focus()

	s.Update(tea.KeyPressMsg(tea.Key{Text: "/", Code: '/', ShiftedCode: '/'}))
	if s.GetFiltering() {
		t.Fatalf("GetFiltering() = true after / with Filter disabled, want false")
	}
}
