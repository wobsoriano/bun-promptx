package prompt

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mritd/bubbles/prompt"
)

func TestPromptSpaces(t *testing.T) {
	m := &model{input: &prompt.Model{}}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("Foo")},
		{Type: tea.KeySpace, Runes: []rune{' '}},
		{Type: tea.KeyRunes, Runes: []rune("Bar")},
		{Type: tea.KeyEnter},
	} {
		m.Update(key)
	}
	if got := m.Value(); got != "Foo Bar" {
		t.Errorf("got %q, want %q", got, "Foo Bar")
	}
}
