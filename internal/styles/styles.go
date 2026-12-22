package styles

import "charm.land/lipgloss/v2"

var (
	CursorColor             = lipgloss.Color("169")
	FocusedPlaceholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("169"))
	DocStyle     = lipgloss.NewStyle().Margin(1, 2)
	WelcomeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("16")).
			Background(lipgloss.Color("169")).
			PaddingLeft(2).
			PaddingRight(2)
	ListTitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("169")).
			Bold(true).
			Underline(true)
	StatusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("212")).
			Bold(true)
)
