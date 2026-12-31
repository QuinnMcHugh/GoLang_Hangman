package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

func main() {
	if _, err := tea.NewProgram(newModel(PickWord)).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

/*
-build a hangman CLI app

-pick a random word from a text dictionary ✅
-in a loop, take letter guesses, update the limbs left/winning state/letters guessed ✅
-two iterations
	1. first a single line is printed out containing the letter spaces, guesses remaining, and the guessed letters ✅
	2. second actually render a hung person via ascii art and make the whole thing more graphically interesting ✅
		- use a CLI library where the ascii art is fixed in place and there is no line history (nice TUI) ✅
		- also include a fun win/loss animation ✅

-break into multiple files within the same package ✅
-code review
*/

// Found the words.txt list here: https://apiacoa.org/publications/teaching/datasets/google-10000-english.txt
