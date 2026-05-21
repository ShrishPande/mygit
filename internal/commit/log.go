package commit

import (
	"fmt"

	"github.com/shrish/mygit/internal/objects"
	"github.com/shrish/mygit/internal/storage"
)

// Log prints the commit history starting from a given commit hash.
func Log(hash string) error {
	currentHash := hash

	for currentHash != "" {
		objType, content, err := storage.ReadObject(currentHash)
		if err != nil {
			return fmt.Errorf("failed to read commit object %s: %w", currentHash, err)
		}

		if objType != "commit" {
			return fmt.Errorf("object %s is not a commit", currentHash)
		}

		commit, err := objects.ParseCommit(content)
		if err != nil {
			return fmt.Errorf("failed to parse commit %s: %w", currentHash, err)
		}

		fmt.Printf("commit %s\n", currentHash)
		if len(commit.ParentHashes) > 1 {
			// For simplicity in this display, just show parents if merge
			fmt.Printf("Merge: ")
			for _, p := range commit.ParentHashes {
				fmt.Printf("%s ", p[:7])
			}
			fmt.Println()
		}
		
		fmt.Printf("Author: %s\n", commit.Author)
		fmt.Printf("\n    %s\n\n", commit.Message)

		if len(commit.ParentHashes) > 0 {
			// Follow the first parent
			currentHash = commit.ParentHashes[0]
		} else {
			// No more parents
			break
		}
	}

	return nil
}
