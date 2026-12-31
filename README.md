# Gnote 🗒️

![Gnote Demo](./Screenshot/demoImg.png)

A fast, distraction-free terminal note-taking app written in Go using [Bubble Tea v2](https://charm.land/bubbletea/v2), [Bubbles v2](https://charm.land/bubbles/v2), [Lip Gloss v2](https://charm.land/lipgloss/v2), and [Glamour v2](https://charm.land/glamour/v2).

All your notes are saved as Markdown (`.md`) files inside `~/.gnote`.

---

## Features

- **Home Screen & Recent Notes**: Shows the last 3 edited notes with quick-open shortcuts (`1`, `2`, `3`).
- **Create & Edit Notes**: Create new `.md` notes with an active note title, line/word count, and unsaved (`*`) indicator.
- **Daily Note**: Open or create today's dated note (`YYYY-MM-DD.md`) with `Ctrl+T` or `gnote daily`.
- **Scrollable Markdown Preview**: Toggle rendered, scrollable Markdown preview while editing a note (`Ctrl+P`).
- **Browse & Filter Notes**: View all saved notes in a searchable list (`Ctrl+L`).
- **Full-Text Search**: Search across both note filenames and note contents (`Ctrl+F`).
- **Rename Notes**: Rename any note directly from the list view (`Ctrl+R`).
- **Safe Delete & Unsaved Guard**: Delete notes with `y/n` confirmation (`Ctrl+D`) and get prompted before discarding unsaved changes on `Esc`.
- **Custom Notes Folder**: Override `~/.gnote` using `--dir` or `GNOTE_DIR`.
- **In-UI Status Messages**: Clean status and error feedback directly inside the TUI.

---

## Keyboard Shortcuts

| Key | Action |
| --- | --- |
| `1`, `2`, `3` | Open recent note from the home screen |
| `Ctrl+N` | Create a new note |
| `Ctrl+T` | Open today's daily note (`YYYY-MM-DD.md`) |
| `Ctrl+L` | Toggle notes list |
| `Ctrl+F` | Full-text search across notes |
| `Ctrl+R` | Rename selected note (in list view) |
| `Ctrl+P` | Toggle Markdown preview (while editing) |
| `Ctrl+S` | Save and close current note |
| `Ctrl+D` | Delete selected note (with `y/n` confirmation) |
| `Esc` | Go back / close current view |
| `Q` / `Ctrl+C` | Quit Gnote |

---

## Project Structure

```text
.
├── cmd/
│   └── gnote/
│       └── main.go          # Application entry point
├── internal/
│   ├── storage/
│   │   ├── vault.go         # Vault setup, listing, recent notes, and search
│   │   └── vault_test.go    # Storage unit tests
│   ├── styles/
│   │   └── styles.go        # Lip Gloss UI styles
│   └── tui/
│       ├── model.go         # Bubble Tea model, update loop, and views
│       └── model_test.go    # TUI unit tests
├── go.mod
├── go.sum
└── makefile
```

---

## Getting Started

### Prerequisites

- Go `1.27` or later

### Run

```bash
go run ./cmd/gnote
```

Or using `make`:

```bash
make run
```

### Build

```bash
go build -o gnote ./cmd/gnote
```

Or using `make`:

```bash
make build
```

### Install

```bash
go install github.com/omprakash2929/gnote/cmd/gnote@latest
```

Or from source using `make`:

```bash
make install
```

### Custom Notes Directory & Flags

By default, notes are stored in `~/.gnote`. You can change this using the `--dir` flag or the `GNOTE_DIR` environment variable (`--dir` takes priority):

```bash
# Using CLI flag
./gnote --dir ~/my-notes

# Using environment variable
GNOTE_DIR=~/my-notes ./gnote

# Check version
./gnote --version
```

### Quick CLI Commands

You can also list or append notes directly from the terminal without opening the TUI:

```bash
# List all saved notes
./gnote list

# Create or append to a note (or pipe from stdin)
./gnote add todo "Buy milk"
echo "Call dentist" | ./gnote add todo

# Open or create a note directly in the TUI
./gnote edit todo

# Print a note's contents (or render Markdown with --pretty)
./gnote read todo
./gnote read --pretty todo

# Search across note names and contents
./gnote search "milk"

# Delete a note
./gnote rm todo

# Open today's daily note in the TUI
./gnote daily

# Backup all notes to a zip archive
./gnote export backup.zip

# Restore notes from a zip archive
./gnote import backup.zip

# Show vault statistics (notes, lines, words, size)
./gnote stats
```

### Testing

```bash
go test -v ./...
```

Or using `make`:

```bash
make test
```

### Releases

Pre-built binaries for Linux, macOS, and Windows are automatically built and published to **GitHub Releases** whenever a version tag (`v*`) is pushed:

```bash
git tag v1.0.0
git push origin v1.0.0
```
