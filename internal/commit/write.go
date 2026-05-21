package commit

import (
	"fmt"
	"time"

	"github.com/shrish/mygit/internal/objects"
	"github.com/shrish/mygit/internal/storage"
)

// Write creates a new commit object and stores it.
func Write(treeHash string, parentHashes []string, message string) (string, error) {
	// Simple default author/committer for now
	now := time.Now()
	timestamp := fmt.Sprintf("%d %s", now.Unix(), now.Format("-0700"))
	
	authorInfo := fmt.Sprintf("MyGit User <mygit@example.com> %s", timestamp)
	
	commit := &objects.Commit{
		TreeHash:     treeHash,
		ParentHashes: parentHashes,
		Author:       authorInfo,
		Committer:    authorInfo,
		Message:      message,
	}

	content, err := commit.Encode()
	if err != nil {
		return "", fmt.Errorf("failed to encode commit: %w", err)
	}

	hash, err := storage.WriteObject("commit", content)
	if err != nil {
		return "", fmt.Errorf("failed to write commit object: %w", err)
	}

	return hash, nil
}
