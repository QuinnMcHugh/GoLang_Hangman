package main

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestWrongGuessCostsALife(t *testing.T) {
	g := NewGame("go")
	g.handleGuess('x')
	if g.limbsRemaining != 7 {
		t.Errorf("limbsRemaining = %d, want 7", g.limbsRemaining)
	}
}

func TestGuessingAllLettersWins(t *testing.T) {
	g := NewGame("go")
	g.handleGuess('g')
	g.handleGuess('o')
	if g.status() != win {
		t.Errorf("status = %v, want win", g.status())
	}
}

func TestRepeatedGuessIsAnErrorAndFree(t *testing.T) {
	g := NewGame("go")
	g.handleGuess('x')
	if err := g.handleGuess('x'); err == nil {
		t.Error("guessing 'x' twice: got no error, want one")
	}
	if g.limbsRemaining != 7 {
		t.Errorf("limbsRemaining = %d, want 7 (a repeat shouldn't cost a life)", g.limbsRemaining)
	}
}

func TestRunningOutOfLimbsLoses(t *testing.T) {
	g := NewGame("go")
	for _, r := range "abcdefhi" { // 8 wrong letters
		g.handleGuess(r)
	}
	if g.status() != loss {
		t.Errorf("status = %v, want loss", g.status())
	}
}

func TestMaskedWord(t *testing.T) {
	g := NewGame("hello")
	g.handleGuess('l')
	if got, want := g.maskedWord(), "_ _ l l _"; got != want {
		t.Errorf("maskedWord() = %q, want %q", got, want)
	}
}

func TestGallowsHasOnePartPerLimb(t *testing.T) {
	if len(gallowsParts) != maxLimbs {
		t.Errorf("len(gallowsParts) = %d, want maxLimbs (%d)", len(gallowsParts), maxLimbs)
	}
}

// pressKey simulates typing one character into the TUI.
func pressKey(m tea.Model, r rune) tea.Model {
	m, _ = m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	return m
}

func TestTUIKeyPressMakesAGuess(t *testing.T) {
	var m tea.Model = newModel(func() string { return "go" })
	m = pressKey(m, 'x')

	got := m.(model) // type assertion: get our concrete model back out of the interface
	if got.g.limbsRemaining != 7 {
		t.Errorf("limbsRemaining = %d, want 7", got.g.limbsRemaining)
	}
	if !strings.Contains(got.View().Content, "Letters") {
		t.Error("View() is missing the letters section")
	}
}
