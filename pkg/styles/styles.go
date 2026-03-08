package styles

import "github.com/charmbracelet/lipgloss"

var (
	App = lipgloss.NewStyle().
		Background(lipgloss.Color("99")).
		Padding(0, 1)

	Faint = lipgloss.NewStyle().
		Foreground(lipgloss.Color("255")).
		Faint(true)

	Enum = lipgloss.NewStyle().
		Foreground(lipgloss.Color("99")).
		MarginRight(1)
)
