package main

import (
	_ "embed"
	"math/rand/v2"
	"slices"
	"strings"
)

//go:embed words.txt
var wordList string

func PickWord() string {
	words := slices.DeleteFunc(strings.Fields(wordList), func(w string) bool {
		return len(w) < 4
	})

	return words[rand.IntN(len(words))]
}
