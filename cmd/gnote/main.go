package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/omprakash2929/gnote/internal/tui"
)

func main() {
	// Your code here

	p := tea.NewProgram(tui.InitializeMode())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
