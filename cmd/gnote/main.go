package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/omprakash2929/gnote/internal/storage"
	"github.com/omprakash2929/gnote/internal/tui"
)

var version = "dev"

func main() {
	dirFlag := flag.String("dir", "", "custom directory to store notes (overrides GNOTE_DIR)")
	versionFlag := flag.Bool("version", false, "print gnote version")
	flag.Parse()

	if *versionFlag {
		fmt.Printf("gnote %s\n", version)
		return
	}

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
