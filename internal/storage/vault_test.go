package storage

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInitVault(t *testing.T) {
	t.Run("uses custom directory over GNOTE_DIR", func(t *testing.T) {
		envDir := filepath.Join(t.TempDir(), "env-notes")
		customDir := filepath.Join(t.TempDir(), "custom-notes")
		t.Setenv("GNOTE_DIR", envDir)

		if err := InitVault(customDir); err != nil {
			t.Fatalf("InitVault failed: %v", err)
		}
		if VaultDir != customDir {
			t.Fatalf("expected VaultDir %q, got %q", customDir, VaultDir)
		}
		if _, err := os.Stat(customDir); err != nil {
			t.Fatalf("expected custom directory to exist: %v", err)
		}
	})

	t.Run("uses GNOTE_DIR when custom directory is empty", func(t *testing.T) {
		envDir := filepath.Join(t.TempDir(), "env-notes")
		t.Setenv("GNOTE_DIR", envDir)

		if err := InitVault(""); err != nil {
			t.Fatalf("InitVault failed: %v", err)
		}
		if VaultDir != envDir {
			t.Fatalf("expected VaultDir %q, got %q", envDir, VaultDir)
		}
		if _, err := os.Stat(envDir); err != nil {
			t.Fatalf("expected env directory to exist: %v", err)
		}
	})
}

func TestListFiles(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "alpha.md"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0750); err != nil {
		t.Fatal(err)
	}

	items := ListFiles()
	if len(items) != 1 {
		t.Fatalf("expected 1 file item, got %d", len(items))
	}

	item, ok := items[0].(Item)
	if !ok {
		t.Fatalf("expected storage.Item, got %T", items[0])
	}
	if item.Title() != "alpha.md" {
		t.Errorf("expected title %q, got %q", "alpha.md", item.Title())
	}
	if !strings.HasPrefix(item.Description(), "Last modified: ") {
		t.Errorf("unexpected description: %q", item.Description())
	}
}

func TestGetRecentNotes(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	now := time.Now()
	files := []struct {
		name string
		age  time.Duration
	}{
		{"oldest.md", 3 * time.Hour},
		{"middle.md", 2 * time.Hour},
		{"newest.md", 1 * time.Hour},
	}

	for _, f := range files {
		p := filepath.Join(dir, f.name)
		if err := os.WriteFile(p, []byte("content"), 0644); err != nil {
			t.Fatal(err)
		}
		modTime := now.Add(-f.age)
		if err := os.Chtimes(p, modTime, modTime); err != nil {
			t.Fatal(err)
		}
	}

	recent := GetRecentNotes(2)
	if len(recent) != 2 {
		t.Fatalf("expected 2 recent notes, got %d", len(recent))
	}
	if recent[0].Name != "newest.md" {
		t.Errorf("expected first note %q, got %q", "newest.md", recent[0].Name)
	}
	if recent[1].Name != "middle.md" {
		t.Errorf("expected second note %q, got %q", "middle.md", recent[1].Name)
	}
}

func TestSearchNotes(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "todo.md"), []byte("Buy Milk\nWrite Go tests"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "golang.md"), []byte("Bubble Tea TUI"), 0644); err != nil {
		t.Fatal(err)
	}

	t.Run("matches content case-insensitively", func(t *testing.T) {
		results := SearchNotes("milk")
		if len(results) != 1 {
			t.Fatalf("expected 1 match, got %d", len(results))
		}
		item := results[0].(Item)
		if item.Title() != "todo.md" {
			t.Errorf("expected todo.md, got %q", item.Title())
		}
		if !strings.Contains(item.Description(), "Buy Milk") {
			t.Errorf("expected snippet in description, got %q", item.Description())
		}
	})

	t.Run("matches filename", func(t *testing.T) {
		results := SearchNotes("golang")
		if len(results) != 1 {
			t.Fatalf("expected 1 match, got %d", len(results))
		}
		item := results[0].(Item)
		if item.Title() != "golang.md" {
			t.Errorf("expected golang.md, got %q", item.Title())
		}
	})

	t.Run("empty query returns all files", func(t *testing.T) {
		results := SearchNotes("   ")
		if len(results) != 2 {
			t.Fatalf("expected 2 results, got %d", len(results))
		}
	})
}

func TestAppendQuickNote(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	path, err := AppendQuickNote("quick", "first line")
	if err != nil {
		t.Fatalf("AppendQuickNote failed: %v", err)
	}
	if filepath.Base(path) != "quick.md" {
		t.Errorf("expected quick.md, got %q", filepath.Base(path))
	}

	if _, err := AppendQuickNote("quick.md", "second line"); err != nil {
		t.Fatalf("second AppendQuickNote failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	expected := "first line\nsecond line\n"
	if string(data) != expected {
		t.Errorf("expected %q, got %q", expected, string(data))
	}
}

func TestReadAndDeleteNote(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	if _, err := AppendQuickNote("sample", "hello cli"); err != nil {
		t.Fatalf("AppendQuickNote failed: %v", err)
	}

	content, err := ReadNote("sample")
	if err != nil {
		t.Fatalf("ReadNote failed: %v", err)
	}
	if content != "hello cli\n" {
		t.Errorf("expected %q, got %q", "hello cli\n", content)
	}

	deletedPath, err := DeleteNote("sample")
	if err != nil {
		t.Fatalf("DeleteNote failed: %v", err)
	}
	if _, err := os.Stat(deletedPath); !os.IsNotExist(err) {
		t.Fatalf("expected file to be deleted, stat err=%v", err)
	}
}

func TestEnsureDailyNote(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	date := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	name, err := EnsureDailyNote(date)
	if err != nil {
		t.Fatalf("EnsureDailyNote failed: %v", err)
	}
	if name != "2026-12-30.md" {
		t.Errorf("expected 2026-12-30.md, got %q", name)
	}

	p := filepath.Join(dir, name)
	content, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "# 2026-12-30\n\n" {
		t.Errorf("unexpected initial daily note content: %q", string(content))
	}

	// Calling EnsureDailyNote again should not overwrite existing content
	if err := os.WriteFile(p, []byte("# 2026-12-30\n\nMy tasks"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureDailyNote(date); err != nil {
		t.Fatalf("second EnsureDailyNote failed: %v", err)
	}
	content, err = os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "# 2026-12-30\n\nMy tasks" {
		t.Errorf("daily note content was overwritten: %q", string(content))
	}
}

func TestExportVault(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	if _, err := AppendQuickNote("one", "note one"); err != nil {
		t.Fatal(err)
	}
	if _, err := AppendQuickNote("two", "note two"); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(t.TempDir(), "backup.zip")
	count, err := ExportVault(zipPath)
	if err != nil {
		t.Fatalf("ExportVault failed: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 exported notes, got %d", count)
	}

	r, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatalf("zip.OpenReader failed: %v", err)
	}
	defer r.Close()

	if len(r.File) != 2 {
		t.Fatalf("expected 2 files in zip, got %d", len(r.File))
	}

	found := map[string]string{}
	for _, f := range r.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		found[f.Name] = string(data)
	}

	if found["one.md"] != "note one\n" || found["two.md"] != "note two\n" {
		t.Errorf("unexpected zip contents: %+v", found)
	}
}

func TestGetVaultStats(t *testing.T) {
	dir := t.TempDir()
	if err := InitVault(dir); err != nil {
		t.Fatalf("InitVault failed: %v", err)
	}

	if _, err := AppendQuickNote("first", "hello world"); err != nil {
		t.Fatal(err)
	}
	if _, err := AppendQuickNote("second", "one two three"); err != nil {
		t.Fatal(err)
	}

	stats, err := GetVaultStats()
	if err != nil {
		t.Fatalf("GetVaultStats failed: %v", err)
	}
	if stats.TotalNotes != 2 {
		t.Errorf("expected 2 notes, got %d", stats.TotalNotes)
	}
	if stats.TotalWords != 5 {
		t.Errorf("expected 5 total words, got %d", stats.TotalWords)
	}
	if stats.TotalBytes == 0 {
		t.Error("expected non-zero TotalBytes")
	}
	if stats.LatestNote == "" {
		t.Error("expected LatestNote to be populated")
	}
}

func TestImportVault(t *testing.T) {
	srcDir := t.TempDir()
	if err := InitVault(srcDir); err != nil {
		t.Fatalf("InitVault src failed: %v", err)
	}
	if _, err := AppendQuickNote("alpha", "alpha content"); err != nil {
		t.Fatal(err)
	}
	if _, err := AppendQuickNote("beta", "beta content"); err != nil {
		t.Fatal(err)
	}

	zipPath := filepath.Join(t.TempDir(), "backup.zip")
	if _, err := ExportVault(zipPath); err != nil {
		t.Fatalf("ExportVault failed: %v", err)
	}

	destDir := t.TempDir()
	if err := InitVault(destDir); err != nil {
		t.Fatalf("InitVault dest failed: %v", err)
	}

	count, err := ImportVault(zipPath)
	if err != nil {
		t.Fatalf("ImportVault failed: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 imported notes, got %d", count)
	}

	got, err := ReadNote("alpha")
	if err != nil {
		t.Fatalf("ReadNote failed: %v", err)
	}
	if got != "alpha content\n" {
		t.Errorf("expected %q, got %q", "alpha content\n", got)
	}
}
