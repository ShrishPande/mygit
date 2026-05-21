package tree

import (
	"fmt"
	"os"
	"path/filepath"
	
	"github.com/shrish/mygit/internal/objects"
	"github.com/shrish/mygit/internal/storage"
)

// Write recursively traverses a directory, writes blob and tree objects,
// and returns the hash of the resulting tree object.
func Write(dirPath string) (string, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return "", fmt.Errorf("failed to read dir %s: %w", dirPath, err)
	}

	tree := &objects.Tree{}

	for _, entry := range entries {
		name := entry.Name()
		
		// Skip .git directory
		if name == ".git" {
			continue
		}

		fullPath := filepath.Join(dirPath, name)
		
		if entry.IsDir() {
			// Recursively write tree for subdirectory
			hash, err := Write(fullPath)
			if err != nil {
				return "", err
			}
			
			tree.Entries = append(tree.Entries, objects.TreeEntry{
				Mode: "40000",
				Name: name,
				Hash: hash,
			})
		} else {
			// Check if file is executable (simplified)
			info, err := entry.Info()
			if err != nil {
				return "", fmt.Errorf("failed to get info for %s: %w", fullPath, err)
			}
			
			mode := "100644"
			if info.Mode()&0111 != 0 {
				mode = "100755" // Executable file
			}
			
			// Hash and write blob object
			hash, err := objects.HashObject(fullPath, true)
			if err != nil {
				return "", err
			}
			
			tree.Entries = append(tree.Entries, objects.TreeEntry{
				Mode: mode,
				Name: name,
				Hash: hash,
			})
		}
	}

	// Encode tree object
	content, err := tree.Encode()
	if err != nil {
		return "", fmt.Errorf("failed to encode tree: %w", err)
	}

	// Write tree object to storage
	hash, err := storage.WriteObject("tree", content)
	if err != nil {
		return "", fmt.Errorf("failed to write tree object: %w", err)
	}

	return hash, nil
}
