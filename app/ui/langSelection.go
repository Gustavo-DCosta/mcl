package ui

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- Global Constants and Styles ---

// Colors
var (
	accentColor    = lipgloss.Color("#7D56F4")
	primaryText    = lipgloss.Color("#F5F5F5")
	secondaryColor = lipgloss.Color("#AAAAAA")

	// Shared Styles
	focusedStyle = lipgloss.NewStyle().Foreground(accentColor)
	statusStyle  = lipgloss.NewStyle().Foreground(secondaryColor)

	// Flag Select Styles
	flagFrame = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Padding(1, 4). // Increased padding for better separation
			Width(75)

	flagSelectHeader = lipgloss.NewStyle().
				Bold(true).
				Foreground(accentColor).
				Padding(0, 0, 1, 0).
				Render("Select Your Language / Locale")

	// Flag Button Styles (for the text under the flag)
	flagFocusedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#000000")).
				Background(accentColor).
				Padding(0, 2).
				Margin(1, 1).
				Bold(true)

	flagBlurredStyle = lipgloss.NewStyle().
				Foreground(accentColor).
				Background(lipgloss.Color("#1A1A1A")).
				Padding(0, 2).
				Margin(1, 1).
				Border(lipgloss.RoundedBorder()).
				BorderForeground(accentColor)
)

// --- Flag Selection Definitions ---

// FlagOption structure to hold the flag data
type FlagOption struct {
	Code     string
	Name     string
	FilePath string
	AsciiArt string // Loaded content of the file
}

// Initial definition of options and file paths
var flagOptions = []FlagOption{
	{"pt", "Português", "./app/ui/ico/portugal.txt", ""},
	{"gb", "English (UK)", "./app/ui/ico/uk.txt", ""},
	{"fr", "Français", "./app/ui/ico/france.txt", ""},
}

// Helper to read the flag file content
func readFlagFile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		// Create a box placeholder if the file is missing
		placeholder := fmt.Sprintf("\n[ ERROR ]\n%s\n[ MISSING ]\n", path)
		return placeholder, fmt.Errorf("could not read file: %w", err)
	}
	return strings.TrimSpace(string(content)), nil
}

// flagSelectModel handles the initial flag selection screen
type flagSelectModel struct {
	choices  []FlagOption
	cursor   int // which choice is currently selected
	width    int
	height   int
	quitting bool
}

func initialFlagSelectModel() flagSelectModel {
	// Load ASCII art content into the choices once
	choices := flagOptions
	for i := range choices {
		art, err := readFlagFile(choices[i].FilePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
		}
		choices[i].AsciiArt = art
	}

	return flagSelectModel{
		choices: choices,
		cursor:  0,
	}
}

// --- Model Implementation ---

func (m flagSelectModel) Init() tea.Cmd {
	return tea.EnterAltScreen
}

func (m flagSelectModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyUp, tea.KeyLeft:
			m.cursor--
			if m.cursor < 0 {
				m.cursor = len(m.choices) - 1
			}

		case tea.KeyDown, tea.KeyRight:
			m.cursor++
			if m.cursor >= len(m.choices) {
				m.cursor = 0
			}

		case tea.KeyEnter:
			// 1. Call the required Launcher function
			lang := m.choices[m.cursor].Code
			Launcher(lang)

			// 2. Quit the TUI application immediately after calling Launcher
			m.quitting = true
			return m, tea.Quit

		case tea.KeyEsc, tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m flagSelectModel) View() string {
	if m.quitting {
		return "\nApplication Closed.\n\n"
	}

	header := flagSelectHeader

	var langOptions []string
	for i, opt := range m.choices {
		var flagStyle lipgloss.Style
		var textStyle lipgloss.Style

		// Determine focus style
		if m.cursor == i {
			flagStyle = focusedStyle.Copy().Bold(true)
			textStyle = flagFocusedStyle
		} else {
			// Blurred style uses the background color of the flag frame
			flagStyle = lipgloss.NewStyle().Foreground(secondaryColor)
			textStyle = flagBlurredStyle
		}

		// 1. Render the ASCII art of the flag
		flagArt := flagStyle.Render(opt.AsciiArt)

		// 2. Render the language name/button text
		buttonText := textStyle.Render(opt.Name)

		// 3. Combine them vertically
		optionBlock := lipgloss.JoinVertical(lipgloss.Center,
			flagArt,
			buttonText,
		)
		langOptions = append(langOptions, optionBlock)
	}

	// Join all language blocks horizontally
	optionsView := lipgloss.JoinHorizontal(lipgloss.Bottom, langOptions...)

	content := lipgloss.JoinVertical(lipgloss.Center,
		header,
		optionsView,
		"\n",
		statusStyle.Render("Use arrow keys or TAB to navigate, ENTER to select and launch!"),
	)

	// Ensure the frame width is wide enough for the options
	dynamicFrame := flagFrame.Copy().Width(lipgloss.Width(optionsView) + 8)

	appView := dynamicFrame.Render(content)

	// Center the selection screen
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		appView,
	)
}

func LangSelection() {
	p := tea.NewProgram(initialFlagSelectModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running application: %v\n", err)
		os.Exit(1)
	}
}
