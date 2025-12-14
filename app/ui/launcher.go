package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// --- Model and State Definitions ---

// Constants for the focused element in the TUI
const (
	inputField = iota
	downloadButton
	dryRunButton
)

// Global styles using Lip Gloss
var (
	// Colors
	LauncherAccentColor    = lipgloss.Color("#7D56F4") // Purple/Violet
	LauncherPrimaryText    = lipgloss.Color("#F5F5F5") // Light Gray
	LauncherSecondaryColor = lipgloss.Color("#AAAAAA") // Darker Gray

	// Style Definitions
	LauncherFocusedStyle = lipgloss.NewStyle().Foreground(accentColor)
	LauncherBlurredStyle = lipgloss.NewStyle().Foreground(secondaryColor)

	// Status Style (FIX: Defined as a Style object, not just a Color)
	LauncherStatusStyle = lipgloss.NewStyle().Foreground(secondaryColor)

	// Button Styles
	buttonBase = lipgloss.NewStyle().Padding(0, 2).Margin(1, 1).Border(lipgloss.RoundedBorder())

	// Focused Button
	focusedButton = buttonBase.Copy().Foreground(primaryText).Background(accentColor).BorderForeground(accentColor)

	// Blurred Button
	blurredButton = buttonBase.Copy().Foreground(secondaryColor).BorderForeground(secondaryColor)

	// Main Application Frame
	appFrame = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accentColor).
			Padding(1, 2).
			Width(60) // Fixed width for a contained application feel

	// Header Style
	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor).
			Padding(0, 0, 1, 0)
)

// Model holds the entire application state
type model struct {
	textInput textinput.Model
	focus     int
	status    string
	quitting  bool

	// Terminal Dimensions for centering
	width  int
	height int
}

// Initial function to create the model
func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Enter URL or Text"
	ti.Focus()
	ti.CharLimit = 256
	ti.Width = 50
	ti.PromptStyle = focusedStyle
	ti.TextStyle = focusedStyle

	return model{
		textInput: ti,
		focus:     inputField,
		status:    "Ready. Use Tab/Shift+Tab to navigate, Enter to confirm, Esc to quit.",
	}
}

// --- Init, Update, and View Implementations ---

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	// Handle resizing the window for centering
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEsc, tea.KeyCtrlC:
			m.quitting = true
			return m, tea.Quit

		case tea.KeyTab, tea.KeyShiftTab:
			s := 1 // Tab
			if msg.Type == tea.KeyShiftTab {
				s = -1 // Shift+Tab
			}

			// Cycle focus
			m.focus = (m.focus + s) % 3
			if m.focus < 0 {
				m.focus = 2
			}

			// Update text input styling and focus state
			if m.focus == inputField {
				m.textInput.PromptStyle = focusedStyle
				m.textInput.TextStyle = focusedStyle
				cmd = m.textInput.Focus()
			} else {
				// Blur the text input when focus moves to a button
				m.textInput.PromptStyle = LauncherBlurredStyle
				m.textInput.TextStyle = LauncherBlurredStyle
				m.textInput.Blur()
			}
			return m, cmd

		case tea.KeyEnter:
			// Handle the action based on the focused element
			if m.focus == downloadButton {
				m.handleDownload()
			} else if m.focus == dryRunButton {
				m.handleDryRun()
			}

			// If text input is focused, Enter is handled by the textinput component
			if m.focus == inputField {
				m.textInput, cmd = m.textInput.Update(msg)
			}
			return m, cmd
		}

	}

	// Delegate update to the text input component if it's focused
	if m.focus == inputField {
		m.textInput, cmd = m.textInput.Update(msg)
	}
	return m, cmd
}

func (m model) View() string {
	if m.quitting {
		// FIX 1: Don't call .String() on tea.ExitAltScreen. tea.Quit command handles the exit.
		return "\nApplication Closed.\n\n"
	}

	// 1. Header
	header := headerStyle.Render("TUI Downloader Application")

	// 2. Input Field
	inputView := m.textInput.View()

	// 3. Buttons
	downloadBtn := m.renderButton("Download", downloadButton)
	dryRunBtn := m.renderButton("Dry Run", dryRunButton)

	// Combine buttons side-by-side
	buttonsView := lipgloss.JoinHorizontal(lipgloss.Top, downloadBtn, dryRunBtn)

	// 4. Status/Output
	// FIX 2: Use the newly created statusStyle.Render() instead of trying to call Render() on a Color.
	statusView := statusStyle.Render("Status: " + m.status)

	// Join all parts into the content block
	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		"Input Link:",
		inputView,
		buttonsView,
		"\n",
		statusView,
	)

	// 5. Apply the App Frame
	appView := appFrame.Render(content)

	// 6. Center the whole application frame in the terminal
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		appView,
	)
}

// renderButton styles the buttons based on focus
func (m model) renderButton(text string, buttonID int) string {
	if m.focus == buttonID {
		return focusedButton.Render(text)
	}
	return blurredButton.Render(text)
}

// --- Action Handlers (Placeholders) ---

func (m *model) handleDownload() {
	input := m.textInput.Value()
	if input == "" {
		m.status = "Error: Input cannot be empty!"
		return
	}
	// **TO-DO:** Replace this with your actual download logic
	m.status = fmt.Sprintf("Action: Starting download for '%s'", input)
}

func (m *model) handleDryRun() {
	input := m.textInput.Value()
	if input == "" {
		m.status = "Error: Input cannot be empty!"
		return
	}
	// **TO-DO:** Replace this with your actual dry run logic
	m.status = fmt.Sprintf("Action: Executing Dry Run on '%s'. Output simulated.", input)
}

// --- Main Function ---

func Launcher(language string) {
	_ = language
	// Added tea.WithAltScreen() here to ensure the TUI opens in a full-screen environment.
	p := tea.NewProgram(initialModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running application: %v\n", err)
		os.Exit(1)
	}
}
