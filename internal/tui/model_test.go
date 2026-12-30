package tui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/omprakash2929/gnote/internal/storage"
)

func setupTestModel(t *testing.T, files map[string]string) (Model, string) {
	t.Helper()
	dir := t.TempDir()
	if err := storage.InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("WriteFile %s failed: %v", name, err)
		}
	}
	return InitializeMode(), dir
}

func updateModel(m Model, msg tea.Msg) Model {
	updated, _ := m.Update(msg)
	return updated.(Model)
}

func TestOpenRecentNoteShortcut(t *testing.T) {
	m, _ := setupTestModel(t, map[string]string{
		"hello.md": "# Hello World",
	})
	defer func() { _ = m.closeCurrentNote() }()

	m = updateModel(m, tea.KeyPressMsg{Code: '1', Text: "1"})
	if m.currentFile == nil {
		t.Fatal("expected currentFile to be opened when pressing 1")
	}
	if m.noteTextArea.Value() != "# Hello World" {
		t.Errorf("expected note content %q, got %q", "# Hello World", m.noteTextArea.Value())
	}
}

func TestDeleteConfirmationFlow(t *testing.T) {
	m, dir := setupTestModel(t, map[string]string{
		"delete-me.md": "bye",
	})

	// Open list and trigger delete
	m = updateModel(m, tea.KeyPressMsg{Code: 'l', Mod: tea.ModCtrl})
	if !m.showingList {
		t.Fatal("expected showingList to be true")
	}

	m = updateModel(m, tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	if !m.confirmDelete || m.noteToDelete != "delete-me.md" {
		t.Fatalf("expected confirmDelete for delete-me.md, got confirmDelete=%v noteToDelete=%q", m.confirmDelete, m.noteToDelete)
	}

	// Cancel with 'n'
	m = updateModel(m, tea.KeyPressMsg{Code: 'n', Text: "n"})
	if m.confirmDelete {
		t.Fatal("expected confirmDelete to reset after pressing n")
	}
	if _, err := os.Stat(filepath.Join(dir, "delete-me.md")); err != nil {
		t.Fatalf("expected file to still exist after canceling delete: %v", err)
	}

	// Confirm with 'y'
	m = updateModel(m, tea.KeyPressMsg{Code: 'd', Mod: tea.ModCtrl})
	m = updateModel(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	if m.confirmDelete {
		t.Fatal("expected confirmDelete to reset after pressing y")
	}
	if _, err := os.Stat(filepath.Join(dir, "delete-me.md")); !os.IsNotExist(err) {
		t.Fatalf("expected file to be deleted, stat err=%v", err)
	}
}

func TestUnsavedChangesPrompt(t *testing.T) {
	m, _ := setupTestModel(t, map[string]string{
		"draft.md": "initial",
	})
	defer func() { _ = m.closeCurrentNote() }()

	m = updateModel(m, tea.KeyPressMsg{Code: '1', Text: "1"})
	m.noteTextArea.SetValue("modified content")

	// Pressing Esc with unsaved changes should prompt
	m = updateModel(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.confirmDiscard {
		t.Fatal("expected confirmDiscard to be true on Esc with unsaved changes")
	}
	if m.currentFile == nil {
		t.Fatal("expected currentFile to remain open while confirming discard")
	}

	// Pressing 'n' keeps editor open
	m = updateModel(m, tea.KeyPressMsg{Code: 'n', Text: "n"})
	if m.confirmDiscard || m.currentFile == nil {
		t.Fatal("expected editor to stay open after pressing n")
	}

	// Pressing Esc then 'y' discards and closes
	m = updateModel(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	m = updateModel(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	if m.confirmDiscard || m.currentFile != nil {
		t.Fatal("expected note to close after confirming discard with y")
	}
}

func TestPreviewToggle(t *testing.T) {
	m, _ := setupTestModel(t, map[string]string{
		"readme.md": "# Title\n\nSome text",
	})
	defer func() { _ = m.closeCurrentNote() }()

	m = updateModel(m, tea.KeyPressMsg{Code: '1', Text: "1"})
	m = updateModel(m, tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	if !m.previewMode {
		t.Fatal("expected previewMode to be true after Ctrl+P")
	}

	m = updateModel(m, tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	if m.previewMode {
		t.Fatal("expected previewMode to be false after second Ctrl+P")
	}
}

func TestTypingQInEditorDoesNotQuit(t *testing.T) {
	m, _ := setupTestModel(t, map[string]string{
		"note.md": "hello",
	})
	defer func() { _ = m.closeCurrentNote() }()

	m = updateModel(m, tea.KeyPressMsg{Code: '1', Text: "1"})
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil {
		if _, isQuit := cmd().(tea.QuitMsg); isQuit {
			t.Fatal("pressing 'q' inside the editor should not quit the app")
		}
	}
}

func TestDailyNoteShortcut(t *testing.T) {
	m, dir := setupTestModel(t, nil)
	defer func() { _ = m.closeCurrentNote() }()

	m = updateModel(m, tea.KeyPressMsg{Code: 't', Mod: tea.ModCtrl})
	if m.currentFile == nil {
		t.Fatal("expected daily note to open after Ctrl+T")
	}

	expectedName := time.Now().Format("2006-01-02") + ".md"
	if filepath.Base(m.currentFile.Name()) != expectedName {
		t.Errorf("expected daily note %q, got %q", expectedName, filepath.Base(m.currentFile.Name()))
	}
	if _, err := os.Stat(filepath.Join(dir, expectedName)); err != nil {
		t.Fatalf("expected daily note file to exist on disk: %v", err)
	}
}
