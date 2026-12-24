package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/omprakash2929/gnote/internal/storage"
	"github.com/omprakash2929/gnote/internal/tui"
)

func main() {
	dirFlag := flag.String("dir", "", "custom directory to store notes (overrides GNOTE_DIR)")
	flag.Parse()

	if err := storage.InitVault(*dirFlag); err != nil {
		fmt.Printf("Error initializing vault directory: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(tui.InitializeMode())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
