package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	msg string
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	}
	return m, nil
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
	help := "Ctrl+N: New Note | Ctrl+L: list | Esc: back/Save Note | Ctrl+Q/Q: Quit !"
	return tea.NewView(fmt.Sprintf("\n%s\n\n%s\n\n%s", welcome, view, help))
}

func initializeMode() model {
	return model{
		msg: "Hello, Gnote!",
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
