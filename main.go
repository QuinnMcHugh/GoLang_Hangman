package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"os"
	"strings"
)

func readLetter(scanner *bufio.Scanner, guessedLetters map[rune]struct{}) (rune, error) {
	for {
		fmt.Print("Your guess: ")
		if !scanner.Scan() {
			return 0, io.EOF
		}
		input := strings.ToLower(strings.TrimSpace(scanner.Text()))
		runes := []rune(input)
		var guess rune
		if len(runes) > 0 {
			guess = runes[0]
		}

		if guess == 0 {
			fmt.Println("Could not read input. Please enter one letter.")
		} else if guess < 'a' || guess > 'z' {
			fmt.Println("Please enter a valid letter guess.")
		} else if _, ok := guessedLetters[guess]; ok {
			fmt.Printf("The guess '%c' has already been tried.\n", guess)
		} else {
			return guess, nil
		}
	}
}

func main() {
	fmt.Println("Welcome to hangman!")

	g := NewGame(PickWord())
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("A random word has been selected.")

	for {
		switch g.status() {
		case win:
			fmt.Printf("\nYou won with %d guesses remaining! The word was: %s.\n", g.limbsRemaining, g.secretWord)
			return
		case loss:
			fmt.Printf("\nYou lost :( The word was: %s.\n", g.secretWord)
			return
		}

		g.print()
		guess, err := readLetter(scanner, g.guessedLetters)

		if err != nil {
			fmt.Println("\n\nGoodbye! The word was:", g.secretWord)
			return
		}

		g.handleGuess(guess)
	}
}

/*
-build a hangman CLI app

-pick a random word from a text dictionary ✅
-in a loop, take letter guesses, update the limbs left/winning state/letters guessed ✅
-two iterations
	1. first a single line is printed out containing the letter spaces, guesses remaining, and the guessed letters ✅
	2. second actually render a hung person via ascii art and make the whole thing more graphically interesting ⚡️
		- use a CLI library where the ascii art is fixed in place and there is no line history (nice TUI)
		- also include a fun win/loss animation

-break into multiple files within the same package
-code review
*/

// Found the words.txt list here: https://apiacoa.org/publications/teaching/datasets/google-10000-english.txt
