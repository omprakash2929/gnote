package storage

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
)

type noteMeta struct {
	name    string
	modTime time.Time
}

var VaultDir string

func InitVault(customDir string) error {
	dir := strings.TrimSpace(customDir)
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv("GNOTE_DIR"))
	}
	if dir == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("getting user home directory: %w", err)
		}
		dir = filepath.Join(homeDir, ".gnote")
	} else if strings.HasPrefix(dir, "~/") || dir == "~" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("getting user home directory: %w", err)
		}
		dir = filepath.Join(homeDir, strings.TrimPrefix(dir, "~"))
	}

	if err := os.MkdirAll(dir, 0750); err != nil {
		return fmt.Errorf("creating vault directory: %w", err)
	}
	VaultDir = dir
	return nil
}

type Item struct {
	title, desc string
}

func (i Item) Title() string       { return i.title }
func (i Item) Description() string { return i.desc }
func (i Item) FilterValue() string { return i.title }

func ListFiles() []list.Item {
	items := make([]list.Item, 0)
	entries, err := os.ReadDir(VaultDir)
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
			items = append(items, Item{
				title: entry.Name(),
				desc:  fmt.Sprintf("Last modified: %s", modTime),
			})
		}
	}
	return items
}

type RecentNote struct {
	Name    string
	ModTime string
}

func GetRecentNotes(limit int) []RecentNote {
	entries, err := os.ReadDir(VaultDir)
	if err != nil {
		fmt.Printf("Error reading vault directory: %v\n", err)
		return nil
	}
	var notes []noteMeta
	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				fmt.Printf("Error getting file info: %v\n", err)
				continue
			}
			notes = append(notes, noteMeta{
				name:    entry.Name(),
				modTime: info.ModTime(),
			})
		}
	}
	// Sort notes by modification time in descending order
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].modTime.After(notes[j].modTime)
	})
	if len(notes) > limit {
		notes = notes[:limit]
	}
	result := make([]RecentNote, 0, len(notes))
	for _, n := range notes {
		result = append(result, RecentNote{
			Name:    n.name,
			ModTime: n.modTime.Format("02 Jan 15:04"),
		})
	}
	return result
}

func SearchNotes(query string) []list.Item {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return ListFiles()
	}

	items := make([]list.Item, 0)
	entries, err := os.ReadDir(VaultDir)
	if err != nil {
		return items
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		contentBytes, err := os.ReadFile(filepath.Join(VaultDir, name))
		if err != nil {
			continue
		}
		content := string(contentBytes)
		nameMatch := strings.Contains(strings.ToLower(name), q)
		contentMatch := strings.Contains(strings.ToLower(content), q)
		if !nameMatch && !contentMatch {
			continue
		}

		desc := "Filename match"
		if contentMatch {
			for _, line := range strings.Split(content, "\n") {
				if strings.Contains(strings.ToLower(line), q) {
					snippet := strings.TrimSpace(line)
					if len(snippet) > 60 {
						snippet = snippet[:60] + "..."
					}
					desc = fmt.Sprintf("Match: %s", snippet)
					break
				}
			}
		}

		items = append(items, Item{
			title: name,
			desc:  desc,
		})
	}
	return items
}

func AppendQuickNote(name, text string) (string, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return "", fmt.Errorf("note name cannot be empty")
	}
	if !strings.HasSuffix(cleanName, ".md") {
		cleanName += ".md"
	}

	filePath := filepath.Join(VaultDir, cleanName)
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return "", fmt.Errorf("opening note: %w", err)
	}
	defer f.Close()

	if text != "" {
		if _, err := f.WriteString(text + "\n"); err != nil {
			return "", fmt.Errorf("writing note: %w", err)
		}
	}
	return filePath, nil
}

func resolveNoteName(name string) (string, error) {
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return "", fmt.Errorf("note name cannot be empty")
	}
	if !strings.HasSuffix(cleanName, ".md") {
		cleanName += ".md"
	}
	return cleanName, nil
}

func ReadNote(name string) (string, error) {
	cleanName, err := resolveNoteName(name)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(VaultDir, cleanName))
	if err != nil {
		return "", fmt.Errorf("reading note: %w", err)
	}
	return string(data), nil
}

func DeleteNote(name string) (string, error) {
	cleanName, err := resolveNoteName(name)
	if err != nil {
		return "", err
	}
	filePath := filepath.Join(VaultDir, cleanName)
	if err := os.Remove(filePath); err != nil {
		return "", fmt.Errorf("deleting note: %w", err)
	}
	return filePath, nil
}

func EnsureDailyNote(date time.Time) (string, error) {
	fileName := date.Format("2006-01-02") + ".md"
	filePath := filepath.Join(VaultDir, fileName)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		header := fmt.Sprintf("# %s\n\n", date.Format("2006-01-02"))
		if err := os.WriteFile(filePath, []byte(header), 0644); err != nil {
			return "", fmt.Errorf("creating daily note: %w", err)
		}
	} else if err != nil {
		return "", fmt.Errorf("checking daily note: %w", err)
	}

	return fileName, nil
}

func ExportVault(destPath string) (int, error) {
	outPath := strings.TrimSpace(destPath)
	if outPath == "" {
		outPath = fmt.Sprintf("gnote-backup-%s.zip", time.Now().Format("2006-01-02"))
	}
	if !strings.HasSuffix(strings.ToLower(outPath), ".zip") {
		outPath += ".zip"
	}

	entries, err := os.ReadDir(VaultDir)
	if err != nil {
		return 0, fmt.Errorf("reading vault directory: %w", err)
	}

	outFile, err := os.Create(outPath)
	if err != nil {
		return 0, fmt.Errorf("creating zip file: %w", err)
	}
	defer outFile.Close()

	zw := zip.NewWriter(outFile)
	count := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		srcFile, err := os.Open(filepath.Join(VaultDir, entry.Name()))
		if err != nil {
			_ = zw.Close()
			return 0, fmt.Errorf("opening %s: %w", entry.Name(), err)
		}
		w, err := zw.Create(entry.Name())
		if err != nil {
			_ = srcFile.Close()
			_ = zw.Close()
			return 0, fmt.Errorf("adding %s to zip: %w", entry.Name(), err)
		}
		if _, err := io.Copy(w, srcFile); err != nil {
			_ = srcFile.Close()
			_ = zw.Close()
			return 0, fmt.Errorf("copying %s: %w", entry.Name(), err)
		}
		_ = srcFile.Close()
		count++
	}

	if err := zw.Close(); err != nil {
		return 0, fmt.Errorf("finalizing zip: %w", err)
	}
	return count, nil
}

type VaultStats struct {
	VaultDir   string
	TotalNotes int
	TotalLines int
	TotalWords int
	TotalBytes int64
	LatestNote string
	LatestTime string
}

func GetVaultStats() (VaultStats, error) {
	stats := VaultStats{VaultDir: VaultDir}
	entries, err := os.ReadDir(VaultDir)
	if err != nil {
		return stats, fmt.Errorf("reading vault directory: %w", err)
	}

	var latestMod time.Time
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		stats.TotalNotes++
		stats.TotalBytes += info.Size()

		if info.ModTime().After(latestMod) {
			latestMod = info.ModTime()
			stats.LatestNote = entry.Name()
			stats.LatestTime = latestMod.Format("02 Jan 2006 15:04")
		}

		data, err := os.ReadFile(filepath.Join(VaultDir, entry.Name()))
		if err != nil {
			continue
		}
		text := string(data)
		if text != "" {
			stats.TotalLines += strings.Count(text, "\n") + 1
			stats.TotalWords += len(strings.Fields(text))
		}
	}
	return stats, nil
}

func ImportVault(zipPath string) (int, error) {
	r, err := zip.OpenReader(strings.TrimSpace(zipPath))
	if err != nil {
		return 0, fmt.Errorf("opening zip file: %w", err)
	}
	defer r.Close()

	count := 0
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		baseName := filepath.Base(f.Name)
		if baseName == "" || baseName == "." || baseName == ".." {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return count, fmt.Errorf("reading %s from zip: %w", baseName, err)
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return count, fmt.Errorf("extracting %s: %w", baseName, err)
		}

		destPath := filepath.Join(VaultDir, baseName)
		if err := os.WriteFile(destPath, data, 0644); err != nil {
			return count, fmt.Errorf("writing %s: %w", baseName, err)
		}
		count++
	}
	return count, nil
}
