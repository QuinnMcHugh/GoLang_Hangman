package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type gameStatus int

const (
	stillPlaying gameStatus = iota
	win
	loss
)

type game struct {
	secretWord     string
	guessedLetters map[rune]struct{}
	limbsRemaining int
}

func NewGame(word string) *game {
	return &game{
		secretWord:     word,
		guessedLetters: make(map[rune]struct{}),
		limbsRemaining: 8,
	}
}

func (g *game) status() gameStatus {
	// Check for win
	allLettersGuessed := true
	for _, v := range g.secretWord {
		if _, ok := g.guessedLetters[v]; !ok {
			allLettersGuessed = false
			break
		}
	}
	if allLettersGuessed {
		return win
	}

	// Check for Loss
	if g.limbsRemaining <= 0 {
		return loss
	}

	return stillPlaying
}

func (g *game) maskedWord() string {
	wordWithUnderscores := []string{}
	for _, v := range g.secretWord {
		if _, ok := g.guessedLetters[v]; ok {
			wordWithUnderscores = append(wordWithUnderscores, string(v))
		} else {
			wordWithUnderscores = append(wordWithUnderscores, "_")
		}
	}
	return strings.Join(wordWithUnderscores, " ")
}

func (g *game) print() {
	// Print current state (letter spaces (some filled in for correct guesses), guesses remaining, letters guessed so far)
	fmt.Println("\nWord:", g.maskedWord())

	var b strings.Builder
	for i, r := range slices.Sorted(maps.Keys(g.guessedLetters)) {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteRune(r)
	}

	pastGuesses := b.String()
	if pastGuesses == "" {
		pastGuesses = "(none)"
	}
	fmt.Printf("\nMisses left: %d. Past guesses: %s\n", g.limbsRemaining, pastGuesses)
}

func (g *game) handleGuess(r rune) {
	g.guessedLetters[r] = struct{}{}

	// If their guess missed
	if !strings.ContainsRune(g.secretWord, r) {
		g.limbsRemaining--
	}
}
