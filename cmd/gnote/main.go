package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
		fmt.Println("  add <name> [text]     Create or append to a note (supports stdin pipe)")
		fmt.Println("  edit <name>           Open or create a note directly in TUI")
		fmt.Println("  read [--pretty] <name> Print a note (use --pretty to render Markdown)")
		fmt.Println("  search <query>        Search note names and contents")
		fmt.Println("  rm <name>             Delete a note")
		fmt.Println("  daily                 Open today's daily note (YYYY-MM-DD.md) in TUI")
		fmt.Println("  export [file.zip]     Backup all notes to a zip archive")
		fmt.Println("  import <file.zip>     Restore notes from a zip archive")
		fmt.Println("  stats                 Show vault statistics")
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
		var stdin io.Reader
		if stat, err := os.Stdin.Stat(); err == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
			stdin = os.Stdin
		}
		if err := runCLI(args, *prettyFlag, stdin, os.Stdout); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}

	p := tea.NewProgram(tui.InitializeMode())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func runCLI(args []string, prettyFlag bool, in io.Reader, out io.Writer) error {
	switch args[0] {
	case "list":
		items := storage.ListFiles()
		if len(items) == 0 {
			fmt.Fprintln(out, "No notes found.")
			return nil
		}
		for _, it := range items {
			item := it.(storage.Item)
			fmt.Fprintf(out, "- %s (%s)\n", item.Title(), item.Description())
		}
		return nil
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("Usage: gnote add <name> [text]")
		}
		text := strings.Join(args[2:], " ")
		if text == "" && in != nil {
			if data, err := io.ReadAll(in); err == nil {
				text = strings.TrimRight(string(data), "\r\n")
			}
		}
		path, err := storage.AppendQuickNote(args[1], text)
		if err != nil {
			return fmt.Errorf("Error saving note: %w", err)
		}
		fmt.Fprintf(out, "Saved note to %s\n", path)
		return nil
	case "edit":
		if len(args) < 2 {
			return fmt.Errorf("Usage: gnote edit <name>")
		}
		path, err := storage.AppendQuickNote(args[1], "")
		if err != nil {
			return fmt.Errorf("Error opening note: %w", err)
		}
		m := tui.InitializeMode().OpenNote(filepath.Base(path))
		p := tea.NewProgram(m)
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("Alas, there's been an error: %w", err)
		}
		return nil
	case "read":
		pretty := prettyFlag
		noteName := ""
		for _, a := range args[1:] {
			if a == "--pretty" || a == "-pretty" {
				pretty = true
			} else if noteName == "" {
				noteName = a
			}
		}
		if noteName == "" {
			return fmt.Errorf("Usage: gnote read [--pretty] <name>")
		}
		content, err := storage.ReadNote(noteName)
		if err != nil {
			return fmt.Errorf("Error reading note: %w", err)
		}
		if pretty {
			renderer, err := glamour.NewTermRenderer(
				glamour.WithStandardStyle("dark"),
				glamour.WithWordWrap(80),
			)
			if err == nil {
				if rendered, err := renderer.Render(content); err == nil {
					fmt.Fprint(out, rendered)
					return nil
				}
			}
		}
		fmt.Fprint(out, content)
		return nil
	case "search":
		if len(args) < 2 {
			return fmt.Errorf("Usage: gnote search <query>")
		}
		query := strings.Join(args[1:], " ")
		results := storage.SearchNotes(query)
		if len(results) == 0 {
			fmt.Fprintln(out, "No matching notes found.")
			return nil
		}
		for _, it := range results {
			item := it.(storage.Item)
			fmt.Fprintf(out, "- %s (%s)\n", item.Title(), item.Description())
		}
		return nil
	case "rm", "delete":
		if len(args) < 2 {
			return fmt.Errorf("Usage: gnote rm <name>")
		}
		path, err := storage.DeleteNote(args[1])
		if err != nil {
			return fmt.Errorf("Error deleting note: %w", err)
		}
		fmt.Fprintf(out, "Deleted note %s\n", path)
		return nil
	case "daily":
		fileName, err := storage.EnsureDailyNote(time.Now())
		if err != nil {
			return fmt.Errorf("Error opening daily note: %w", err)
		}
		m := tui.InitializeMode().OpenNote(fileName)
		p := tea.NewProgram(m)
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("Alas, there's been an error: %w", err)
		}
		return nil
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
			return fmt.Errorf("Error exporting notes: %w", err)
		}
		fmt.Fprintf(out, "Exported %d note(s) to %s\n", count, dest)
		return nil
	case "import":
		if len(args) < 2 {
			return fmt.Errorf("Usage: gnote import <file.zip>")
		}
		count, err := storage.ImportVault(args[1])
		if err != nil {
			return fmt.Errorf("Error importing notes: %w", err)
		}
		fmt.Fprintf(out, "Imported %d note(s) from %s\n", count, args[1])
		return nil
	case "stats":
		stats, err := storage.GetVaultStats()
		if err != nil {
			return fmt.Errorf("Error getting vault stats: %w", err)
		}
		fmt.Fprintf(out, "Vault:  %s\n", stats.VaultDir)
		fmt.Fprintf(out, "Notes:  %d\n", stats.TotalNotes)
		fmt.Fprintf(out, "Lines:  %d\n", stats.TotalLines)
		fmt.Fprintf(out, "Words:  %d\n", stats.TotalWords)
		fmt.Fprintf(out, "Size:   %d bytes\n", stats.TotalBytes)
		if stats.LatestNote != "" {
			fmt.Fprintf(out, "Latest: %s (%s)\n", stats.LatestNote, stats.LatestTime)
		}
		return nil
	default:
		return fmt.Errorf("Unknown command %q. Use 'gnote list', 'gnote add <name> [text]', 'gnote edit <name>', 'gnote read [--pretty] <name>', 'gnote search <query>', 'gnote rm <name>', 'gnote daily', 'gnote export [file.zip]', 'gnote import <file.zip>', 'gnote stats', or run 'gnote' for TUI.", args[0])
	}
}
