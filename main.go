package main

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	vaultDir                string
	cursorColor             = lipgloss.Color("169")
	focusedPlaceholderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("169"))
	docStyle = lipgloss.NewStyle().Margin(1, 2)
)

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error getting user home directory: %v\n", err)
		os.Exit(1)
	}
	vaultDir = fmt.Sprintf("%s/.gnote", homeDir)
}

type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type model struct {
	newFileInput           textinput.Model
	createFileInputVisible bool
	currentFile            *os.File
	noteTextArea           textarea.Model
	list                   list.Model
	showingList            bool
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h, msg.Height-v-5)

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+d":
			if m.currentFile != nil {
				fmt.Printf("File Does not exisit: %s\n", m.currentFile.Name())
			}
			noteName := m.list.SelectedItem().(item).title
			var filePath = fmt.Sprintf("%s/%s", vaultDir, noteName)
			fmt.Printf("\n Deleting file: %s\n", noteName)
			if err := os.Remove(filePath); err != nil {
				fmt.Printf("Error deleting file: %v\n", err)
				return m, nil
			}
			noteList := listFiles()
			m.list.SetItems(noteList)
			return m, nil

		case "esc":
			if m.createFileInputVisible {
				m.createFileInputVisible = false
			}
			if m.currentFile != nil {
				m.noteTextArea.SetValue("")
				m.currentFile = nil
			}
			if m.showingList {
				if m.list.FilterState() == list.Filtering {
					break
				}
				m.showingList = false
			}

			return m, nil
		case "ctrl+c", "q":
			return m, tea.Quit
		case "ctrl+n":
			m.createFileInputVisible = true
			return m, nil
		case "ctrl+l":
			noteList := listFiles()
			m.list.SetItems(noteList)
			m.showingList = !m.showingList
			return m, nil
		case "ctrl+s":
			//? textarea vlaue -> write it in that file descriptor and close it
			if m.currentFile == nil {
				break
			}
			if err := m.currentFile.Truncate(0); err != nil {
				fmt.Printf("can not save the file: %v\n", err)
				return m, nil
			}
			if _, err := m.currentFile.Seek(0, 0); err != nil {
				fmt.Printf("can not save the file: %v\n", err)
				return m, nil
			}
			if _, err := m.currentFile.WriteString(m.noteTextArea.Value()); err != nil {
				fmt.Printf("can not save the file: %v\n", err)
				return m, nil
			}
			if err := m.currentFile.Close(); err != nil {
				fmt.Printf("can not close the file: %v\n", err)
			}
			m.currentFile = nil
			m.noteTextArea.SetValue("")
			return m, nil
		case "enter":
			if m.currentFile != nil {
				break
			}
			if m.showingList {
				item, ok := m.list.SelectedItem().(item)
				if ok {
					filePath := fmt.Sprintf("%s/%s", vaultDir, item.title)
					content, err := os.ReadFile(filePath)
					if err != nil {
						fmt.Printf("Error reading file: %v\n", err)
						return m, nil
					}
					m.noteTextArea.SetValue(string(content))

					f, err := os.OpenFile(filePath, os.O_RDWR, 0644)
					if err != nil {
						fmt.Printf("Error opening file: %v\n", err)
						return m, nil
					}
					m.currentFile = f
					m.showingList = false

				}
				return m, nil
			}
			// todo: create a new file
			fileName := m.newFileInput.Value()
			if fileName != "" {
				filePath := fmt.Sprintf("%s/%s.md", vaultDir, fileName)
				if _, err := os.Stat(filePath); err == nil {
					fmt.Printf("File %s already exists!\n", fileName)
					return m, nil
				}
				f, err := os.Create(filePath)
				if err != nil {
					fmt.Printf("Error creating file: %v\n", err)
					return m, nil
				}
				m.currentFile = f
				m.createFileInputVisible = false
				m.newFileInput.SetValue("")

			}
			return m, nil
		}
	}

	if m.createFileInputVisible {
		m.newFileInput, cmd = m.newFileInput.Update(msg)
	}
	if m.currentFile != nil {
		m.noteTextArea, cmd = m.noteTextArea.Update(msg)
	}
	if m.showingList {
		m.list, cmd = m.list.Update(msg)
	}
	return m, cmd
}

func (m model) View() tea.View {
	var style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("16")).
		Background(lipgloss.Color("169")).
		PaddingLeft(2).
		PaddingRight(2)

	welcome := style.Render("Welcome to Gnote!🗒️")
	help := "Ctrl+N: New Note | Ctrl+L: list | Esc: back |Ctrl+S: save | Ctrl+D: Delete | Ctrl+Q/Q: Quit !"
	view := ""
	if m.createFileInputVisible {
		view = m.newFileInput.View()
	}
	if m.currentFile != nil {
		view = m.noteTextArea.View()
	}
	if m.showingList {
		view = m.list.View()
	}

	return tea.NewView(fmt.Sprintf("\n%s\n\n%s\n\n%s", welcome, view, help))
}

func initializeMode() model {
	err := os.MkdirAll(vaultDir, 0750)
	if err != nil {
		fmt.Printf("Error creating vault directory: %v\n", err)
		os.Exit(1)
	}
	//? Initialize the text input model for creating a new file
	ti := textinput.New()
	ti.Placeholder = "New File"
	ti.Focus()
	ti.CharLimit = 156
	s := ti.Styles()
	s.Cursor.Color = cursorColor
	s.Focused.Prompt = focusedPlaceholderStyle
	ti.SetStyles(s)

	//? Initialize the text area model for writing notes
	ta := textarea.New()
	ta.Placeholder = "Write your note here..."
	ta.ShowLineNumbers = false
	sa := ta.Styles()
	sa.Cursor.Color = cursorColor
	ta.SetStyles(sa)
	// ta.SetStyles(textarea.DefaultStyles(true)) // default to dark styles.
	ta.Focus()

	//? Initialize the list model for displaying files
	noteList := listFiles()
	finalList := list.New(noteList, list.NewDefaultDelegate(), 0, 0)
	finalList.Title = "Your Notes📂"
	finalList.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("169")).
		Bold(true).
		Underline(true)

	//! Return the initialized model
	return model{
		newFileInput:           ti,
		createFileInputVisible: false,
		noteTextArea:           ta,
		list:                   finalList,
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

func listFiles() []list.Item {
	items := make([]list.Item, 0)
	entries, err := os.ReadDir(vaultDir)
	if err != nil {
		fmt.Printf("Error reading vault directory: %v\n", err)
		return items
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				fmt.Printf("Error getting file info: %v\n", err)
				continue
			}
			modTime := info.ModTime().Format("2006-01-02 15:04:05")
			items = append(items, item{
				title: entry.Name(),
				desc:  fmt.Sprintf("Last modified: %s", modTime),
			})
		}
	}
	return items

}
