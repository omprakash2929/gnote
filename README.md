# Gnote 🗒️

![Gnote Demo](./Screenshot/demoImg.png)

A fast, distraction-free terminal note-taking app written in Go using [Bubble Tea v2](https://charm.land/bubbletea/v2), [Bubbles v2](https://charm.land/bubbles/v2), [Lip Gloss v2](https://charm.land/lipgloss/v2), and [Glamour v2](https://charm.land/glamour/v2).

All your notes are saved as Markdown (`.md`) files inside `~/.gnote`.

---

## Features

- **Home Screen & Recent Notes**: Shows the last 3 edited notes with quick-open shortcuts (`1`, `2`, `3`).
- **Create & Edit Notes**: Create new `.md` notes and write directly in the terminal editor.
- **Markdown Preview**: Toggle rendered Markdown preview while editing a note (`Ctrl+P`).
- **Browse & Filter Notes**: View all saved notes in a searchable list (`Ctrl+L`).
- **Full-Text Search**: Search across both note filenames and note contents (`Ctrl+F`).
- **Rename Notes**: Rename any note directly from the list view (`Ctrl+R`).
- **Safe Delete**: Delete notes with a `y/n` confirmation prompt (`Ctrl+D`).
- **In-UI Status Messages**: Clean status and error feedback directly inside the TUI.

---

## Keyboard Shortcuts

| Key | Action |
| --- | --- |
| `1`, `2`, `3` | Open recent note from the home screen |
| `Ctrl+N` | Create a new note |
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
│   │   └── vault.go         # Vault setup, listing, recent notes, and search
│   ├── styles/
│   │   └── styles.go        # Lip Gloss UI styles
│   └── tui/
│       └── model.go         # Bubble Tea model, update loop, and views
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

### Custom Notes Directory

By default, notes are stored in `~/.gnote`. You can change this using the `--dir` flag or the `GNOTE_DIR` environment variable (`--dir` takes priority):

```bash
# Using CLI flag
./gnote --dir ~/my-notes

# Using environment variable
GNOTE_DIR=~/my-notes ./gnote
```
