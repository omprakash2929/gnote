package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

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

	args := flag.Args()
	if len(args) > 0 {
		switch args[0] {
		case "list":
			items := storage.ListFiles()
			if len(items) == 0 {
				fmt.Println("No notes found.")
				return
			}
			for _, it := range items {
				item := it.(storage.Item)
				fmt.Printf("- %s (%s)\n", item.Title(), item.Description())
			}
			return
		case "add":
			if len(args) < 2 {
				fmt.Println("Usage: gnote add <name> [text]")
				os.Exit(1)
			}
			text := strings.Join(args[2:], " ")
			path, err := storage.AppendQuickNote(args[1], text)
			if err != nil {
				fmt.Printf("Error saving note: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Saved note to %s\n", path)
			return
		case "read":
			if len(args) < 2 {
				fmt.Println("Usage: gnote read <name>")
				os.Exit(1)
			}
			content, err := storage.ReadNote(args[1])
			if err != nil {
				fmt.Printf("Error reading note: %v\n", err)
				os.Exit(1)
			}
			fmt.Print(content)
			return
		case "rm", "delete":
			if len(args) < 2 {
				fmt.Println("Usage: gnote rm <name>")
				os.Exit(1)
			}
			path, err := storage.DeleteNote(args[1])
			if err != nil {
				fmt.Printf("Error deleting note: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Deleted note %s\n", path)
			return
		case "daily":
			fileName, err := storage.EnsureDailyNote(time.Now())
			if err != nil {
				fmt.Printf("Error opening daily note: %v\n", err)
				os.Exit(1)
			}
			m := tui.InitializeMode().OpenNote(fileName)
			p := tea.NewProgram(m)
			if _, err := p.Run(); err != nil {
				fmt.Printf("Alas, there's been an error: %v", err)
				os.Exit(1)
			}
			return
		default:
			fmt.Printf("Unknown command %q. Use 'gnote list', 'gnote add <name> [text]', 'gnote read <name>', 'gnote rm <name>', 'gnote daily', or run 'gnote' for TUI.\n", args[0])
			os.Exit(1)
		}
	}

	p := tea.NewProgram(tui.InitializeMode())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
