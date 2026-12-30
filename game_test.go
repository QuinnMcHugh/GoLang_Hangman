package main

import "testing"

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
