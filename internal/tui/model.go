package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/glamour/v2"
	"github.com/omprakash2929/gnote/internal/storage"
	"github.com/omprakash2929/gnote/internal/styles"
)

type Model struct {
	newFileInput           textinput.Model
	createFileInputVisible bool
	currentFile            *os.File
	noteTextArea           textarea.Model
	list                   list.Model
	showingList            bool
	confirmDelete          bool
	noteToDelete           string
	recentNotes            []storage.RecentNote
	stats                  storage.VaultStats
	statusMsg              string
	previewMode            bool
	previewViewport        viewport.Model
	windowWidth            int
	renameInput            textinput.Model
	renaming               bool
	noteToRename           string
	searchInput            textinput.Model
	searching              bool
	originalContent        string
	confirmDiscard         bool
}

func (m Model) isHomeScreen() bool {
	return !m.createFileInputVisible && m.currentFile == nil && !m.showingList && !m.confirmDelete && !m.renaming && !m.searching && !m.confirmDiscard
}

func (m Model) refreshHomeData() Model {
	m.recentNotes = storage.GetRecentNotes(3)
	if stats, err := storage.GetVaultStats(); err == nil {
		m.stats = stats
	}
	return m
}

func (m Model) closeCurrentNote() Model {
	if m.currentFile != nil {
		if err := m.currentFile.Close(); err != nil {
			m.statusMsg = fmt.Sprintf("❌ Error closing file: %v", err)
		}
		m.currentFile = nil
	}
	m.noteTextArea.SetValue("")
	m.originalContent = ""
	m.previewMode = false
	m.previewViewport.SetContent("")
	return m
}

func (m Model) OpenNote(fileName string) Model {
	filePath := fmt.Sprintf("%s/%s", storage.VaultDir, fileName)
	content, err := os.ReadFile(filePath)
	if err != nil {
		m.statusMsg = fmt.Sprintf("❌ Error reading file: %v", err)
		return m
	}
	m.noteTextArea.SetValue(string(content))
	m.originalContent = string(content)

	f, err := os.OpenFile(filePath, os.O_RDWR, 0644)
	if err != nil {
		m.statusMsg = fmt.Sprintf("❌ Error opening file: %v", err)
		return m
	}
	m.currentFile = f
	m.showingList = false
	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		h, v := styles.DocStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-5)
		m.noteTextArea.SetWidth(msg.Width - h)
		m.noteTextArea.SetHeight(msg.Height - v - 6)
		m.previewViewport.SetWidth(msg.Width - h)
		m.previewViewport.SetHeight(msg.Height - v - 6)

	case tea.KeyMsg:
		m.statusMsg = ""
		if m.confirmDiscard {
			switch msg.String() {
			case "y", "Y":
				m = m.closeCurrentNote()
				m.confirmDiscard = false
				m.statusMsg = "Discarded unsaved changes"
				return m, nil
			case "n", "N", "esc":
				m.confirmDiscard = false
				return m, nil
			}
			return m, nil
		}
		if m.confirmDelete {
			switch msg.String() {
			case "y", "Y":
				filePath := fmt.Sprintf("%s/%s", storage.VaultDir, m.noteToDelete)
				if err := os.Remove(filePath); err != nil {
					m.statusMsg = fmt.Sprintf("❌ Error deleting file: %v", err)
				} else {
					m.list.SetItems(storage.ListFiles())
					m = m.refreshHomeData()
					m.statusMsg = fmt.Sprintf("🗑️ Deleted %s", m.noteToDelete)
				}
				m.confirmDelete = false
				m.noteToDelete = ""
				return m, nil
			case "n", "N", "esc":
				m.confirmDelete = false
				m.noteToDelete = ""
				return m, nil
			}
			return m, nil
		}
		if m.renaming {
			switch msg.String() {
			case "esc":
				m.renaming = false
				m.noteToRename = ""
				m.renameInput.SetValue("")
				return m, nil
			case "enter":
				newName := strings.TrimSpace(m.renameInput.Value())
				if newName != "" {
					if !strings.HasSuffix(newName, ".md") {
						newName += ".md"
					}
					if newName != m.noteToRename {
						oldPath := fmt.Sprintf("%s/%s", storage.VaultDir, m.noteToRename)
						newPath := fmt.Sprintf("%s/%s", storage.VaultDir, newName)
						if _, err := os.Stat(newPath); err == nil {
							m.statusMsg = fmt.Sprintf("⚠️ File %s already exists!", newName)
							return m, nil
						}
						if err := os.Rename(oldPath, newPath); err != nil {
							m.statusMsg = fmt.Sprintf("❌ Error renaming file: %v", err)
						} else {
							m.list.SetItems(storage.ListFiles())
							m = m.refreshHomeData()
							m.statusMsg = fmt.Sprintf("✏️ Renamed to %s", newName)
						}
					}
				}
				m.renaming = false
				m.noteToRename = ""
				m.renameInput.SetValue("")
				return m, nil
			}
			m.renameInput, cmd = m.renameInput.Update(msg)
			return m, cmd
		}
		if m.searching {
			switch msg.String() {
			case "esc":
				m.searching = false
				m.searchInput.SetValue("")
				return m, nil
			case "enter":
				query := strings.TrimSpace(m.searchInput.Value())
				results := storage.SearchNotes(query)
				m.list.SetItems(results)
				m.list.Title = fmt.Sprintf("🔍 Search: %q (%d found)", query, len(results))
				m.searching = false
				m.showingList = true
				return m, nil
			}
			m.searchInput, cmd = m.searchInput.Update(msg)
			return m, cmd
		}
		switch msg.String() {

		case "ctrl+d":
			if !m.showingList {
				return m, nil
			}
			item, ok := m.list.SelectedItem().(storage.Item)
			if ok {
				m.noteToDelete = item.Title()
				m.confirmDelete = true
			}
			m.recentNotes = storage.GetRecentNotes(3)
			return m, nil

		case "esc":
			if m.createFileInputVisible {
				m.createFileInputVisible = false
			}
			if m.currentFile != nil {
				if m.noteTextArea.Value() != m.originalContent {
					m.confirmDiscard = true
					return m, nil
				}
				m = m.closeCurrentNote()
			}
			if m.showingList {
				if m.list.FilterState() == list.Filtering {
					break
				}
				m.showingList = false
			}

			return m, nil
		case "ctrl+c":
			return m, tea.Quit
		case "q":
			if m.currentFile != nil || m.createFileInputVisible || (m.showingList && m.list.FilterState() == list.Filtering) {
				break
			}
			return m, tea.Quit
		case "1", "2", "3":
			if m.isHomeScreen() {
				idx := int(msg.String()[0] - '1')
				if idx < len(m.recentNotes) {
					m = m.OpenNote(m.recentNotes[idx].Name)
				}
				return m, nil
			}
		case "ctrl+t":
			if m.currentFile != nil {
				break
			}
			fileName, err := storage.EnsureDailyNote(time.Now())
			if err != nil {
				m.statusMsg = fmt.Sprintf("❌ Error opening daily note: %v", err)
				return m, nil
			}
			m.createFileInputVisible = false
			m.showingList = false
			m = m.OpenNote(fileName)
			m = m.refreshHomeData()
			return m, nil
		case "ctrl+n":
			m.createFileInputVisible = true
			m = m.refreshHomeData()
			return m, nil
		case "ctrl+l":
			noteList := storage.ListFiles()
			m.list.Title = "Your Notes📂"
			m.list.SetItems(noteList)
			m.showingList = !m.showingList
			return m, nil
		case "ctrl+f":
			if m.currentFile != nil {
				return m, nil
			}
			m.searching = true
			m.searchInput.SetValue("")
			m.createFileInputVisible = false
			m.showingList = false
			return m, nil
		case "ctrl+r":
			if !m.showingList || m.currentFile != nil {
				return m, nil
			}
			item, ok := m.list.SelectedItem().(storage.Item)
			if ok {
				m.noteToRename = item.Title()
				m.renameInput.SetValue(strings.TrimSuffix(item.Title(), ".md"))
				m.renaming = true
			}
			return m, nil
		case "ctrl+p":
			if m.currentFile == nil {
				break
			}
			if m.previewMode {
				m.previewMode = false
				return m, nil
			}
			wrapWidth := m.windowWidth - 4
			if wrapWidth <= 0 {
				wrapWidth = 80
			}
			renderer, err := glamour.NewTermRenderer(
				glamour.WithStandardStyle("dark"),
				glamour.WithWordWrap(wrapWidth),
			)
			if err != nil {
				m.statusMsg = fmt.Sprintf("❌ Preview error: %v", err)
				return m, nil
			}
			rendered, err := renderer.Render(m.noteTextArea.Value())
			if err != nil {
				m.statusMsg = fmt.Sprintf("❌ Preview error: %v", err)
				return m, nil
			}
			m.previewViewport.SetContent(rendered)
			m.previewViewport.GotoTop()
			m.previewMode = true
			return m, nil
		case "ctrl+s":
			//? textarea vlaue -> write it in that file descriptor and close it
			if m.currentFile == nil {
				break
			}
			if err := m.currentFile.Truncate(0); err != nil {
				m.statusMsg = fmt.Sprintf("❌ Cannot save file: %v", err)
				return m, nil
			}
			if _, err := m.currentFile.Seek(0, 0); err != nil {
				m.statusMsg = fmt.Sprintf("❌ Cannot save file: %v", err)
				return m, nil
			}
			if _, err := m.currentFile.WriteString(m.noteTextArea.Value()); err != nil {
				m.statusMsg = fmt.Sprintf("❌ Cannot save file: %v", err)
				return m, nil
			}
			if err := m.currentFile.Close(); err != nil {
				m.statusMsg = fmt.Sprintf("❌ Cannot close file: %v", err)
			} else {
				m.statusMsg = "✅ Note saved!"
			}
			m.currentFile = nil
			m = m.closeCurrentNote()
			m = m.refreshHomeData()
			return m, nil
		case "enter":
			if m.currentFile != nil {
				break
			}
			if m.showingList {
				item, ok := m.list.SelectedItem().(storage.Item)
				if ok {
					m = m.OpenNote(item.Title())
				}
				return m, nil
			}
			// todo: create a new file
			fileName := m.newFileInput.Value()
			if fileName != "" {
				filePath := fmt.Sprintf("%s/%s.md", storage.VaultDir, fileName)
				if _, err := os.Stat(filePath); err == nil {
					m.statusMsg = fmt.Sprintf("⚠️ File %s already exists!", fileName)
					return m, nil
				}
				f, err := os.Create(filePath)
				if err != nil {
					m.statusMsg = fmt.Sprintf("❌ Error creating file: %v", err)
					return m, nil
				}
				m.currentFile = f
				m.originalContent = ""
				m.createFileInputVisible = false
				m.newFileInput.SetValue("")
				m = m.refreshHomeData()

			}
			return m, nil
		}
	}

	if m.createFileInputVisible {
		m.newFileInput, cmd = m.newFileInput.Update(msg)
	}
	if m.currentFile != nil {
		if m.previewMode {
			m.previewViewport, cmd = m.previewViewport.Update(msg)
		} else {
			m.noteTextArea, cmd = m.noteTextArea.Update(msg)
		}
	}
	if m.showingList {
		m.list, cmd = m.list.Update(msg)
	}
	return m, cmd
}

func (m Model) View() tea.View {
	welcome := styles.WelcomeStyle.Render("Welcome to Gnote!🗒️")
	help := "Ctrl+N: New | Ctrl+T: Daily | Ctrl+L: List | Ctrl+F: Search | Ctrl+R: Rename | Ctrl+P: Preview | Ctrl+S: Save | Ctrl+D: Delete | Esc: Back | Q: Quit"
	view := ""
	if view == "" {
		welcomeBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("169")).
			Padding(1, 3).
			Render(
				"✨ Welcome to Gnote — Your Fast Terminal Notebook ✨\n\n" +
					"Write, organize, and manage your Markdown notes\n" +
					"without ever leaving your terminal.\n\n" +
					"Quick Shortcuts:\n" +
					"  • Ctrl+N   →  Create a new note\n" +
					"  • Ctrl+T   →  Open today's daily note\n" +
					"  • Ctrl+L   →  Browse & open your saved notes\n" +
					"  • Ctrl+S   →  Save and close current note\n" +
					"  • Ctrl+D   →  Delete selected note\n" +
					"  • Esc      →  Go back to home\n" +
					"  • Ctrl+C/Q →  Quit Gnote\n\n" +
					fmt.Sprintf("📂 Notes folder: %s\n", storage.VaultDir) +
					fmt.Sprintf("📊 Vault: %d notes • %d words", m.stats.TotalNotes, m.stats.TotalWords),
			)
		recentSection := "\n🕒 Recent Notes (Press 1-3 to open):\n"
		if len(m.recentNotes) == 0 {
			recentSection += "  No notes yet. Press Ctrl+N to create one!"
		} else {
			for i, note := range m.recentNotes {
				recentSection += fmt.Sprintf("  %d. %s (%s)\n", i+1, note.Name, note.ModTime)
			}
		}
		view = welcomeBox + "\n" + recentSection
	}
	if m.createFileInputVisible {
		view = m.newFileInput.View()
	}
	if m.currentFile != nil {
		content := m.noteTextArea.Value()
		title := filepath.Base(m.currentFile.Name())
		if content != m.originalContent {
			title += " *"
		}
		lines := 0
		if content != "" {
			lines = strings.Count(content, "\n") + 1
		}
		words := len(strings.Fields(content))
		stats := fmt.Sprintf("%d lines • %d words", lines, words)
		if m.previewMode {
			view = fmt.Sprintf("📖 %s  |  %s (Preview — Ctrl+P to edit)\n\n%s", title, stats, m.previewViewport.View())
		} else {
			view = fmt.Sprintf("📝 %s  |  %s\n\n%s", title, stats, m.noteTextArea.View())
		}
	}
	if m.showingList {
		view = m.list.View()
	}
	if m.confirmDelete {
		view = fmt.Sprintf("Are you sure you want to delete %q? (y/n)", m.noteToDelete)
	}
	if m.confirmDiscard {
		view = "⚠️ You have unsaved changes. Discard them? (y/n)"
	}
	if m.renaming {
		view = fmt.Sprintf("Rename %q to:\n\n%s", m.noteToRename, m.renameInput.View())
	}
	if m.searching {
		view = fmt.Sprintf("🔍 Full-Text Search (Enter to search, Esc to cancel):\n\n%s", m.searchInput.View())
	}

	statusLine := ""
	if m.statusMsg != "" {
		statusLine = "\n" + styles.StatusStyle.Render(m.statusMsg)
	}

	return tea.NewView(fmt.Sprintf("\n%s\n\n%s%s\n\n%s", welcome, view, statusLine, help))
}

func InitializeMode() Model {
	//? Initialize the text input model for creating a new file
	ti := textinput.New()
	ti.Placeholder = "New File"
	ti.Focus()
	ti.CharLimit = 156
	s := ti.Styles()
	s.Cursor.Color = styles.CursorColor
	s.Focused.Prompt = styles.FocusedPlaceholderStyle
	ti.SetStyles(s)

	//? Initialize the text area model for writing notes
	ta := textarea.New()
	ta.Placeholder = "Write your note here..."
	ta.ShowLineNumbers = false
	sa := ta.Styles()
	sa.Cursor.Color = styles.CursorColor
	ta.SetStyles(sa)
	// ta.SetStyles(textarea.DefaultStyles(true)) // default to dark styles.
	ta.Focus()

	//? Initialize the list model for displaying files
	noteList := storage.ListFiles()
	finalList := list.New(noteList, list.NewDefaultDelegate(), 0, 0)
	finalList.Title = "Your Notes📂"
	finalList.Styles.Title = styles.ListTitleStyle

	//? Initialize the text input model for renaming a file
	ri := textinput.New()
	ri.Placeholder = "New File Name"
	ri.Focus()
	ri.CharLimit = 156
	ri.SetStyles(s)

	//? Initialize the text input model for searching notes
	si := textinput.New()
	si.Placeholder = "Search notes content..."
	si.Focus()
	si.CharLimit = 156
	si.SetStyles(s)

	//? Initialize the viewport model for scrollable markdown preview
	vp := viewport.New(viewport.WithWidth(80), viewport.WithHeight(20))

	//! Return the initialized model
	m := Model{
		newFileInput:           ti,
		createFileInputVisible: false,
		noteTextArea:           ta,
		list:                   finalList,
		renameInput:            ri,
		searchInput:            si,
		previewViewport:        vp,
	}
	return m.refreshHomeData()
}
