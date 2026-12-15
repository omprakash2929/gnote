package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	cursorColor             = lipgloss.Color("169")
	focusedPlaceholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("169"))
)

type model struct {
	newFileInput           textinput.Model
	createFileInputVisible bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "ctrl+n":
			m.createFileInputVisible = true
			return m, nil

		}
	}

	if m.createFileInputVisible {
		m.newFileInput, cmd = m.newFileInput.Update(msg)
	}
	return m, cmd
}

func (m model) View() tea.View {
	var style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("16")).
		Background(lipgloss.Color("169")).
		PaddingLeft(2).
		PaddingRight(2)

	welcome := style.Render("Welcome to Gnote!🗒️")
	view := ""
	if m.createFileInputVisible {
		view = m.newFileInput.View()
	}
	help := "Ctrl+N: New Note | Ctrl+L: list | Esc: back/Save Note | Ctrl+Q/Q: Quit !"
	return tea.NewView(fmt.Sprintf("\n%s\n\n%s\n\n%s", welcome, view, help))
}

func initializeMode() model {
	ti := textinput.New()
	ti.Placeholder = "New File"
	ti.Focus()
	ti.CharLimit = 156
	s := ti.Styles()
	s.Cursor.Color = cursorColor
	s.Focused.Prompt = focusedPlaceholderStyle
	ti.SetStyles(s)
	return model{
		newFileInput:           ti,
		createFileInputVisible: false,
	}
}
func main() {
	// Your code here

	p := tea.NewProgram(initializeMode())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}

}
