package termstyle

import "github.com/charmbracelet/lipgloss"

// Semantic styles for terminal applications
var (
	// Information hierarchy
	Error   = lipgloss.NewStyle().Foreground(lipgloss.Color("1")).Bold(true)
	Success = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	Warning = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	Info    = lipgloss.NewStyle().Foreground(lipgloss.Color("4"))
	Muted   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	// Text emphasis
	Normal   = lipgloss.NewStyle()
	Emphasis = lipgloss.NewStyle().Bold(true)
	Header   = lipgloss.NewStyle().Bold(true).Underline(true)
	Selected = lipgloss.NewStyle().Reverse(true).Padding(0, 1)
)
