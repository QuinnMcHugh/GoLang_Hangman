package main

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ---------------------------------------------------------------------------
// ASCII art
// ---------------------------------------------------------------------------

// gallows is the empty scaffold. Body parts are drawn on top of it.
var gallows = []string{
	"  +---+",
	"      |",
	"      |",
	"      |",
	"      |",
	"      |",
	"=========",
}

// part is one character drawn onto the gallows at a row and column.
type part struct {
	row, col int
	char     rune
}

// gallowsParts are added in order, one per miss. There must be exactly
// maxLimbs of them: TestGallowsHasOnePartPerLimb checks this.
var gallowsParts = []part{
	{1, 2, '|'},  // rope
	{2, 2, 'O'},  // head
	{3, 2, '|'},  // upper body
	{3, 1, '/'},  // left arm
	{3, 3, '\\'}, // right arm
	{4, 2, '|'},  // lower body
	{5, 1, '/'},  // left leg
	{5, 3, '\\'}, // right leg
}

// drawGallows returns the picture after the given number of misses.
func drawGallows(misses int) string {
	// Copy the scaffold into a grid of runes we can change.
	grid := make([][]rune, len(gallows))
	for i, line := range gallows {
		grid[i] = []rune(line)
	}

	for _, p := range gallowsParts[:min(misses, len(gallowsParts))] {
		grid[p.row][p.col] = p.char
	}

	lines := make([]string, len(grid))
	for i, row := range grid {
		lines[i] = string(row)
	}
	return strings.Join(lines, "\n")
}

// The winner dances by switching between these two poses. Each pose has the
// same number of lines as the gallows so the layout doesn't jump around.
var dancePoses = [2]string{
	"\n\n \\o/\n  |\n / \\\n\n=========",
	"\n\n  o\n /|\\\n / \\\n\n=========",
}

// ---------------------------------------------------------------------------
// Styles (Lip Gloss)
// ---------------------------------------------------------------------------

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
	boxStyle     = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(1, 2)
	wordStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("230"))
	labelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	messageStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	helpStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	missedStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	foundStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	wrongStyle   = lipgloss.NewStyle().Faint(true).Foreground(lipgloss.Color("160"))

	// The win/loss banners cycle through these colors, one per animation frame.
	winColors  = []string{"46", "82", "118", "154", "190", "226", "220", "214"}
	lossColors = []string{"196", "160", "124", "88", "124", "160"}
)

// ---------------------------------------------------------------------------
// Bubble Tea model
// ---------------------------------------------------------------------------

// animFrames is how many ticks the win/loss animation runs for.
const animFrames = 24

// tickMsg is sent by the animation timer.
type tickMsg time.Time

func tick() tea.Cmd {
	return tea.Tick(150*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type model struct {
	g        *game
	message  string // feedback for the player, e.g. "you already guessed 'e'"
	frame    int    // current win/loss animation frame
	pickWord func() string
}

// newModel takes the word picker as a parameter so tests can pass a fixed word.
func newModel(pickWord func() string) model {
	return model{g: NewGame(pickWord()), pickWord: pickWord}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		return m.handleKey(msg)

	case tickMsg:
		// Stop ticking if the animation is finished or a new game started.
		if m.g.status() == stillPlaying || m.frame >= animFrames {
			return m, nil
		}
		m.frame++
		return m, tick()
	}

	return m, nil
}

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "esc":
		return m, tea.Quit
	}

	// Once the game is over, letters no longer count as guesses.
	if m.g.status() != stillPlaying {
		switch msg.String() {
		case "enter":
			return newModel(m.pickWord), nil
		case "q":
			return m, tea.Quit
		}
		return m, nil
	}

	// Take the first letter typed, as the scanner version did.
	runes := []rune(strings.ToLower(msg.Text))
	if len(runes) == 0 || runes[0] < 'a' || runes[0] > 'z' {
		m.message = "Type a letter from a to z."
		return m, nil
	}

	if err := m.g.handleGuess(runes[0]); err != nil {
		m.message = err.Error()
		return m, nil
	}
	m.message = ""

	// That guess ended the game: start the win/loss animation.
	if m.g.status() != stillPlaying {
		m.frame = 0
		return m, tick()
	}
	return m, nil
}

func (m model) View() tea.View {
	var b strings.Builder

	b.WriteString(titleStyle.Render("H A N G M A N"))
	b.WriteString("\n\n")
	b.WriteString(m.boxesView())
	b.WriteString("\n\n")

	switch m.g.status() {
	case stillPlaying:
		b.WriteString(messageStyle.Render(m.message))
		b.WriteString("\n")
		b.WriteString(helpStyle.Render("Type a letter to guess • esc to quit"))
	default:
		b.WriteString(m.bannerView())
		b.WriteString("\n")
		b.WriteString(helpStyle.Render("enter: play again • q/esc: quit"))
	}

	v := tea.NewView(b.String())
	v.AltScreen = true // full-screen mode, no scrolling history
	v.WindowTitle = "Hangman"
	return v
}

// boxesView puts the art box and the info box side by side. Both boxes get
// the same height, and the info box a width based on the word's length, so the
// layout doesn't move around during a game.
func (m model) boxesView() string {
	art, info := m.artView(), m.infoView()

	// Width and Height in Lip Gloss include the border (1 on each side)
	// and the padding (1 above/below, 2 left/right).
	height := max(lipgloss.Height(art), lipgloss.Height(info)) + 4
	infoWidth := max(len(alphabetRows[0])*2-1, len(m.g.secretWord)*2-1) + 6

	return lipgloss.JoinHorizontal(lipgloss.Top,
		boxStyle.Height(height).Render(art),
		boxStyle.Height(height).Width(infoWidth).Render(info),
	)
}

// artView draws the left box: the gallows, or the dancing winner.
func (m model) artView() string {
	if m.g.status() == win {
		return dancePoses[m.frame%len(dancePoses)]
	}
	art := drawGallows(m.g.misses())
	if m.g.status() == loss {
		art = missedStyle.Render(art)
	}
	return art
}

// infoView draws the right box: the word, misses left and past guesses.
func (m model) infoView() string {
	word := wordStyle.Render(m.g.maskedWord())
	if m.g.status() == loss {
		word = m.revealedWord()
	}

	return strings.Join([]string{
		labelStyle.Render("Word"),
		word,
		"",
		labelStyle.Render("Misses left"),
		strings.Repeat("♥ ", m.g.limbsRemaining) + strings.Repeat("· ", m.g.misses()),
		"",
		labelStyle.Render("Letters"),
		m.alphabetView(),
	}, "\n")
}

// alphabetRows is the on-screen keyboard. It has a fixed size, unlike a list
// of past guesses, which would grow as the player guesses.
var alphabetRows = []string{"abcdefghijklm", "nopqrstuvwxyz"}

// alphabetView shows every letter: green if found, dim red if a miss,
// and plain if not guessed yet.
func (m model) alphabetView() string {
	rows := make([]string, len(alphabetRows))
	for i, row := range alphabetRows {
		letters := make([]string, 0, len(row))
		for _, r := range row {
			_, guessed := m.g.guessedLetters[r]
			switch {
			case guessed && strings.ContainsRune(m.g.secretWord, r):
				letters = append(letters, foundStyle.Render(string(r)))
			case guessed:
				letters = append(letters, wrongStyle.Render(string(r)))
			default:
				letters = append(letters, string(r))
			}
		}
		rows[i] = strings.Join(letters, " ")
	}
	return strings.Join(rows, "\n")
}

// revealedWord shows the full word after a loss, one more letter per frame.
// Letters the player found are white; letters they missed are red.
func (m model) revealedWord() string {
	letters := []rune(m.g.secretWord)
	shown := min(m.frame, len(letters))

	parts := make([]string, len(letters))
	for i, r := range letters {
		switch _, guessed := m.g.guessedLetters[r]; {
		case guessed:
			parts[i] = wordStyle.Render(string(r))
		case i < shown:
			parts[i] = missedStyle.Render(string(r))
		default:
			parts[i] = "_"
		}
	}
	return strings.Join(parts, " ")
}

// bannerView is the flashing win/loss message.
func (m model) bannerView() string {
	if m.g.status() == win {
		color := winColors[m.frame%len(winColors)]
		text := fmt.Sprintf("★ YOU WIN! ★  %d misses to spare", m.g.limbsRemaining)
		return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(color)).Render(text)
	}

	color := lossColors[m.frame%len(lossColors)]
	text := fmt.Sprintf("✗ GAME OVER ✗  The word was %q", m.g.secretWord)
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(color)).Render(text)
}
