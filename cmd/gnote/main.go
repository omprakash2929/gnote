package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"github.com/omprakash2929/gnote/internal/storage"
	"github.com/omprakash2929/gnote/internal/tui"
)

var version = "dev"

func main() {
	dirFlag := flag.String("dir", "", "custom directory to store notes (overrides GNOTE_DIR)")
	prettyFlag := flag.Bool("pretty", false, "render markdown output in 'read' command")
	versionFlag := flag.Bool("version", false, "print gnote version")

	flag.Usage = func() {
		fmt.Println("gnote - Fast terminal note-taking app (TUI + CLI)")
		fmt.Println("\nUsage:")
		fmt.Println("  gnote [flags]                   Launch interactive TUI")
		fmt.Println("  gnote [flags] <command> [args]  Run a CLI command")
		fmt.Println("\nCommands:")
		fmt.Println("  list                  List all saved notes")
		fmt.Println("  add <name> [text]     Create or append to a note")
		fmt.Println("  read [--pretty] <name> Print a note (use --pretty to render Markdown)")
		fmt.Println("  search <query>        Search note names and contents")
		fmt.Println("  rm <name>             Delete a note")
		fmt.Println("  daily                 Open today's daily note (YYYY-MM-DD.md) in TUI")
		fmt.Println("  export [file.zip]     Backup all notes to a zip archive")
		fmt.Println("  help                  Show this help message")
		fmt.Println("\nFlags:")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *versionFlag {
		fmt.Printf("gnote %s\n", version)
		return
	}

	args := flag.Args()
	if len(args) > 0 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		flag.Usage()
		return
	}

	if err := storage.InitVault(*dirFlag); err != nil {
		fmt.Printf("Error initializing vault directory: %v\n", err)
		os.Exit(1)
	}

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
			pretty := *prettyFlag
			noteName := ""
			for _, a := range args[1:] {
				if a == "--pretty" || a == "-pretty" {
					pretty = true
				} else if noteName == "" {
					noteName = a
				}
			}
			if noteName == "" {
				fmt.Println("Usage: gnote read [--pretty] <name>")
				os.Exit(1)
			}
			content, err := storage.ReadNote(noteName)
			if err != nil {
				fmt.Printf("Error reading note: %v\n", err)
				os.Exit(1)
			}
			if pretty {
				renderer, err := glamour.NewTermRenderer(
					glamour.WithStandardStyle("dark"),
					glamour.WithWordWrap(80),
				)
				if err == nil {
					if rendered, err := renderer.Render(content); err == nil {
						fmt.Print(rendered)
						return
					}
				}
			}
			fmt.Print(content)
			return
		case "search":
			if len(args) < 2 {
				fmt.Println("Usage: gnote search <query>")
				os.Exit(1)
			}
			query := strings.Join(args[1:], " ")
			results := storage.SearchNotes(query)
			if len(results) == 0 {
				fmt.Println("No matching notes found.")
				return
			}
			for _, it := range results {
				item := it.(storage.Item)
				fmt.Printf("- %s (%s)\n", item.Title(), item.Description())
			}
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
		case "export":
			dest := ""
			if len(args) >= 2 {
				dest = args[1]
			}
			if dest == "" {
				dest = fmt.Sprintf("gnote-backup-%s.zip", time.Now().Format("2006-01-02"))
			}
			count, err := storage.ExportVault(dest)
			if err != nil {
				fmt.Printf("Error exporting notes: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Exported %d note(s) to %s\n", count, dest)
			return
		default:
			fmt.Printf("Unknown command %q. Use 'gnote list', 'gnote add <name> [text]', 'gnote read [--pretty] <name>', 'gnote search <query>', 'gnote rm <name>', 'gnote daily', 'gnote export [file.zip]', or run 'gnote' for TUI.\n", args[0])
			os.Exit(1)
		}
	}

	p := tea.NewProgram(tui.InitializeMode())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
