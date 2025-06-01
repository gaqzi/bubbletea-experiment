package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
)

// Question represents a single reflection prompt
type Question struct {
	ID     int
	Title  string // Short name for tabs: "Context", "Challenge", etc.
	Prompt string // Full question text
}

// Model holds all application state
// In Bubble Tea, this is the single source of truth for your app
type Model struct {
	// Question data
	questions       []Question
	currentQuestion int            // Index of currently selected question
	responses       map[int]string // User responses keyed by question ID

	// UI state
	textarea textarea.Model // The text editing component
	width    int            // Terminal width for layout
	height   int            // Terminal height for layout

	// Help system state
	helpSeen    bool // Has user seen help before?
	showingHelp bool // Is help currently visible?

	// Internal state
	quitting bool // Are we shutting down?
}

// Initialize sample questions for our reflection POC
func getReflectionQuestions() []Question {
	return []Question{
		{1, "Context", "What's the current situation you're reflecting on? Describe the background and key details."},
		{2, "Challenge", "What was the biggest obstacle or difficulty you faced in this situation?"},
		{3, "Learning", "What did you discover, realize, or learn from this experience?"},
		{4, "Action", "What will you do differently next time? What specific actions will you take?"},
		{5, "Gratitude", "What are you grateful for from this experience? What positive aspects can you identify?"},
	}
}

// initialModel creates the starting state of our application
func initialModel() Model {
	// Create the textarea component - this handles multi-line text editing
	ta := textarea.New()
	ta.Placeholder = "Start typing your reflection..."
	ta.Focus() // Give it focus so it receives keyboard input immediately

	// Configure textarea behavior
	// ta.CharLimit = 0 // No character limit
	// ta.SetWidth(80)  // Will be adjusted based on terminal size
	// ta.SetHeight(10) // Will be adjusted based on terminal size

	// Show cursor and enable all the emacs shortcuts
	ta.ShowLineNumbers = false // Keep it clean

	questions := getReflectionQuestions()

	return Model{
		questions:       questions,
		currentQuestion: 0,
		responses:       make(map[int]string),
		textarea:        ta,
		helpSeen:        false, // First time users will see help
		showingHelp:     false, // Will be set to true in Init() for first-time users
	}
}

// Init is called once when the program starts
// It can return a command to execute (like setting terminal size)
func (m Model) Init() tea.Cmd {
	// Start the textarea (enables cursor blinking, etc.)
	// Also trigger showing help if it's the first time
	var cmds []tea.Cmd
	cmds = append(cmds, textarea.Blink)

	// Show help on first launch
	if !m.helpSeen {
		// We'll set showingHelp to true in the first Update cycle
		cmds = append(cmds, func() tea.Msg { return showHelpMsg{} })
	}

	// tea.Batch combines multiple commands into one
	return tea.Batch(cmds...)
}

// Custom message types
// In Bubble Tea, everything is a message - even our own custom events
type showHelpMsg struct{}

// Update handles all messages (events) and returns a new model
// This is the heart of Bubble Tea - pure function that describes state changes
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {

	// Handle our custom message to show help
	case showHelpMsg:
		if !m.helpSeen {
			m.showingHelp = true
		}
		return m, nil

	// Handle terminal resize events
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Adjust textarea size based on available space
		// Leave room for question display, tabs, and help
		textareaWidth := min(80, m.width-4)
		textareaHeight := max(5, m.height-8) // Reserve space for UI elements

		m.textarea.SetWidth(textareaWidth)
		m.textarea.SetHeight(textareaHeight)
		return m, nil

	// Handle all keyboard input
	case tea.KeyMsg:
		// If help is showing and user types anything, hide it and mark as seen
		if m.showingHelp && !m.helpSeen {
			m.showingHelp = false
			m.helpSeen = true
			return m, nil
		}

		// Handle special key combinations first (before textarea gets them)
		switch {

		// Quit the application
		case msg.String() == "ctrl+c" || msg.String() == "esc":
			m.quitting = true
			return m, tea.Quit

		// Toggle help display
		case msg.String() == "cmd+?" || msg.String() == "ctrl+?":
			m.showingHelp = !m.showingHelp
			return m, nil

		// Navigate between questions with C-] and C-[
		case msg.String() == "ctrl+]":
			return m.nextQuestion(), nil
		case msg.String() == "ctrl+[":
			return m.prevQuestion(), nil

		// Jump directly to questions with CMD+number
		case strings.HasPrefix(msg.String(), "cmd+") || strings.HasPrefix(msg.String(), "ctrl+"):
			split := strings.SplitAfter(msg.String(), "+")
			if len(split) == 2 {
				if num, err := strconv.Atoi(split[1]); err == nil {
					return m.jumpToQuestion(num - 1), nil // Convert to 0-based index
				}
			}
		}

		// Let the textarea handle all other keyboard input
		// This includes all the emacs shortcuts, typing, etc.
		m.textarea, cmd = m.textarea.Update(msg)

		// Save the current response whenever text changes
		currentQuestionID := m.questions[m.currentQuestion].ID
		m.responses[currentQuestionID] = m.textarea.Value()

		return m, cmd
	}

	// For any other message types, let textarea handle them
	m.textarea, cmd = m.textarea.Update(msg)
	return m, cmd
}

// Helper methods for question navigation

func (m Model) nextQuestion() Model {
	if m.currentQuestion < len(m.questions)-1 {
		return m.switchToQuestion(m.currentQuestion + 1)
	} else if atLastQuestion := m.currentQuestion == len(m.questions)-1; atLastQuestion {
		return m.switchToQuestion(0)
	}

	return m
}

func (m Model) prevQuestion() Model {
	if m.currentQuestion > 0 {
		return m.switchToQuestion(m.currentQuestion - 1)
	} else if atFirstQuestion := m.currentQuestion == 0; atFirstQuestion {
		return m.switchToQuestion(len(m.questions) - 1)
	}

	return m
}

func (m Model) jumpToQuestion(index int) Model {
	if index >= 0 && index < len(m.questions) {
		return m.switchToQuestion(index)
	}
	return m
}

// switchToQuestion handles the logic of moving between questions
func (m Model) switchToQuestion(newIndex int) Model {
	// Save current response before switching
	currentQuestionID := m.questions[m.currentQuestion].ID
	m.responses[currentQuestionID] = m.textarea.Value()

	// Switch to new question
	m.currentQuestion = newIndex
	newQuestionID := m.questions[newIndex].ID

	// Load previous response if it exists
	if response, exists := m.responses[newQuestionID]; exists {
		m.textarea.SetValue(response)
	} else {
		m.textarea.Reset() // Clear the textarea for new question
	}

	// Ensure textarea stays focused
	m.textarea.Focus()

	return m
}

// View renders the current state to a string
// This is called after every Update() to refresh the display
func (m Model) View() string {
	if m.quitting {
		return "Thanks for reflecting! 🌟\n"
	}

	var b strings.Builder

	// Render the question tabs at the top
	b.WriteString(m.renderTabs())
	b.WriteString("\n\n")

	// Render the current question
	b.WriteString(m.renderCurrentQuestion())
	b.WriteString("\n\n")

	// Render the textarea
	b.WriteString(m.textarea.View())

	// Show help overlay if needed
	if m.showingHelp {
		b.WriteString("\n\n")
		b.WriteString(m.renderHelp())
	}

	return b.String()
}

// renderTabs creates the horizontal tab display
func (m Model) renderTabs() string {
	var tabs []string

	for i, question := range m.questions {
		// Determine the visual state of this tab
		var status string
		if i == m.currentQuestion {
			status = "*" // Current question
		} else if _, hasResponse := m.responses[question.ID]; hasResponse && m.responses[question.ID] != "" {
			status = "✓" // Has response
		} else {
			status = "" // No response yet
		}

		// Build the tab string
		tab := fmt.Sprintf("[%d:%s%s]", question.ID, question.Title, status)
		tabs = append(tabs, tab)
	}

	// Handle intelligent wrapping if needed
	// For now, just join with spaces - you could add line-wrapping logic here
	tabLine := strings.Join(tabs, " ")

	// Add some styling - center the tabs
	if m.width > 0 {
		padding := max(0, (m.width-runewidth.StringWidth(tabLine))/2)
		tabLine = strings.Repeat(" ", padding) + tabLine
	}

	return tabLine
}

// renderCurrentQuestion displays the current question text
func (m Model) renderCurrentQuestion() string {
	question := m.questions[m.currentQuestion]

	// Style the question - you could use lipgloss for fancier styling
	questionStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("12")) // Bright blue

	title := fmt.Sprintf("Question %d: %s", question.ID, question.Title)
	styledTitle := questionStyle.Render(title)

	// Add a separator line
	separator := strings.Repeat("─", min(len(title), 50))

	return fmt.Sprintf("%s\n%s\n%s", styledTitle, separator, question.Prompt)
}

// renderHelp creates the help overlay
func (m Model) renderHelp() string {
	helpStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("12")).
		Padding(1).
		Margin(1)

	helpContent := `Help (CMD+? to toggle)

Navigation:
  C-] / C-[       Next/Previous question
  CMD+1-5         Jump directly to question

Editing:
  Standard emacs shortcuts supported
  Multi-line editing enabled
  
Other:
  Ctrl+C          Quit application

Start typing to dismiss this help.`

	return helpStyle.Render(helpContent)
}

// Utility functions
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	// Create the Bubble Tea program
	p := tea.NewProgram(
		initialModel(),
		tea.WithAltScreen(),       // Use alternate screen buffer (like vim/less)
		tea.WithMouseCellMotion(), // Enable mouse support if needed later
	)

	// Run the program
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
		os.Exit(1)
	}
}
