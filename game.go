package main

import (
	"fmt"
	"strings"
)

// maxLimbs is how many wrong guesses the player can make before losing.
// It must match the number of body parts the TUI draws (see gallowsParts).
const maxLimbs = 8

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
		limbsRemaining: maxLimbs,
	}
}

func (g *game) status() gameStatus {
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

	if g.limbsRemaining <= 0 {
		return loss
	}

	return stillPlaying
}

// misses is how many wrong guesses have been made so far.
func (g *game) misses() int {
	return maxLimbs - g.limbsRemaining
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

// handleGuess records a guess and costs a limb if the letter isn't in the word.
// Guessing the same letter twice is an error and changes nothing.
func (g *game) handleGuess(r rune) error {
	if _, ok := g.guessedLetters[r]; ok {
		return fmt.Errorf("you already guessed '%c'", r)
	}

	g.guessedLetters[r] = struct{}{}
	if !strings.ContainsRune(g.secretWord, r) {
		g.limbsRemaining--
	}
	return nil
}
