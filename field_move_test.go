package huh

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// runCmdMsgs runs a command and returns the messages it gives promptly.
func runCmdMsgs(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		if batch, ok := msg.(tea.BatchMsg); ok {
			var out []tea.Msg
			for _, c := range batch {
				out = append(out, runCmdMsgs(c)...)
			}
			return out
		}
		if msg == nil {
			return nil
		}
		return []tea.Msg{msg}
	case <-time.After(50 * time.Millisecond):
		return nil
	}
}

// TestKeyBeforeFieldMoveArrives checks that keys read before an earlier field
// move is applied do not move the focus past a field that fails validation.
func TestKeyBeforeFieldMoveArrives(t *testing.T) {
	var name, password string
	var accept bool
	f := NewForm(NewGroup(
		NewInput().Key("name").Title("Name").Value(&name),
		NewInput().Key("password").Title("Password").Validate(ValidateNotEmpty()).Value(&password),
		NewConfirm().Key("accept").Title("Accept?").Value(&accept),
	))
	for _, msg := range runCmdMsgs(f.Init()) {
		f.Update(msg)
	}

	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	var pending []tea.Cmd
	for _, k := range []tea.KeyPressMsg{
		{Code: 'b', Text: "b"}, {Code: 'o', Text: "o"}, {Code: 'b', Text: "b"},
		enter, enter,
	} {
		_, cmd := f.Update(k)
		pending = append(pending, cmd)
	}
	for len(pending) > 0 {
		cmd := pending[0]
		pending = pending[1:]
		for _, msg := range runCmdMsgs(cmd) {
			_, next := f.Update(msg)
			pending = append(pending, next)
		}
	}

	if focused := f.GetFocusedField().GetKey(); focused != "password" {
		t.Errorf("the focus is on %q: the empty, required password field was passed", focused)
	}
}
