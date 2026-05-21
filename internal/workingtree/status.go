package workingtree

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/shrish/mygit/internal/ignore"
	"github.com/shrish/mygit/internal/index"
	"github.com/shrish/mygit/internal/objects"
)

// Status checks the status of files in the working tree compared to the index.
func Status() error {
	idx, err := index.Read()
	if err != nil {
		return fmt.Errorf("failed to read index: %w", err)
	}

	if len(idx.Entries) == 0 {
		fmt.Println("No commits yet")
		fmt.Println("nothing to commit (create/copy files and use \"git add\" to track)")
		return nil
	}

	fmt.Println("Changes to be committed:")
	// In a full implementation, we'd compare against HEAD.
	// For this phase, we just show what's in the index as "staged"
	
	for _, entry := range idx.Entries {
		fmt.Printf("  (staged) %s\n", entry.Name)
	}
	
	fmt.Println("\nChanges not staged for commit:")
	// Compare index to working tree
	for _, entry := range idx.Entries {
		info, err := os.Stat(entry.Name)
		if os.IsNotExist(err) {
			fmt.Printf("  deleted: %s\n", entry.Name)
			continue
		}
		
		// Very basic modified check: file size or hash
		if uint32(info.Size()) != entry.FileSize {
			fmt.Printf("  modified: %s\n", entry.Name)
			continue
		}
		
		currentHash, err := objects.HashObject(entry.Name, false)
		if err == nil {
			entryHashStr := fmt.Sprintf("%x", entry.Hash)
			if currentHash != entryHashStr {
				fmt.Printf("  modified: %s\n", entry.Name)
			}
		}
	}

	ign, err := ignore.LoadIgnore()
	if err != nil {
		return fmt.Errorf("failed to load .gitignore: %w", err)
	}

	fmt.Println("\nUntracked files:")
	err = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}
		
		cleanPath := filepath.ToSlash(path)
		if cleanPath == "." {
			return nil
		}

		if ign.IsIgnored(cleanPath) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		
		if info.IsDir() {
			return nil
		}

		// Check if it's in the index
		tracked := false
		for _, entry := range idx.Entries {
			if entry.Name == cleanPath {
				tracked = true
				break
			}
		}

		if !tracked {
			fmt.Printf("  %s\n", cleanPath)
		}
		
		return nil
	})
	
	if err != nil {
		return err
	}

	return nil
}
