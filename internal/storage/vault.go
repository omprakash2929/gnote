package storage

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/list"
)

var VaultDir string

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Printf("Error getting user home directory: %v\n", err)
		os.Exit(1)
	}
	VaultDir = fmt.Sprintf("%s/.gnote", homeDir)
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
