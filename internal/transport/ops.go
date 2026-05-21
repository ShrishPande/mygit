package transport

import (
	"fmt"

	"github.com/shrish/mygit/internal/objects"
	"github.com/shrish/mygit/internal/storage"
)

// Fetch fetches all missing objects from the remote for the given target branch.
func Fetch(url, branch string) error {
	t, err := GetTransport(url)
	if err != nil {
		return err
	}
	
	refs, err := t.FetchRefs()
	if err != nil {
		return fmt.Errorf("failed to fetch remote refs: %w", err)
	}
	
	targetHash, exists := refs[branch]
	if !exists {
		return fmt.Errorf("remote branch '%s' not found", branch)
	}
	
	fmt.Printf("Fetching objects for %s (%s)...\n", branch, targetHash[:7])
	
	// We need to recursively fetch the commit, its tree, and all blobs
	return fetchRecursive(t, targetHash)
}

func fetchRecursive(t Transport, hash string) error {
	// If we already have it locally, we don't need to fetch it
	if _, _, err := storage.ReadObject(hash); err == nil {
		return nil
	}

	if err := t.FetchObject(hash); err != nil {
		return err
	}

	objType, content, err := storage.ReadObject(hash)
	if err != nil {
		return err
	}

	if objType == "commit" {
		commit, err := objects.ParseCommit(content)
		if err != nil {
			return err
		}
		// Fetch tree
		if err := fetchRecursive(t, commit.TreeHash); err != nil {
			return err
		}
		// Fetch parents
		for _, p := range commit.ParentHashes {
			if err := fetchRecursive(t, p); err != nil {
				return err
			}
		}
	} else if objType == "tree" {
		tree, err := objects.ParseTree(content)
		if err != nil {
			return err
		}
		// Fetch all children
		for _, entry := range tree.Entries {
			if err := fetchRecursive(t, entry.Hash); err != nil {
				return err
			}
		}
	}

	return nil
}

// Push pushes all necessary objects to the remote and updates the remote ref.
func Push(url, branch string, headHash string) error {
	t, err := GetTransport(url)
	if err != nil {
		return err
	}

	fmt.Printf("Pushing objects to %s...\n", url)
	
	if err := pushRecursive(t, headHash); err != nil {
		return err
	}

	if err := t.UpdateRemoteRef(branch, headHash); err != nil {
		return fmt.Errorf("failed to update remote ref: %w", err)
	}

	return nil
}

func pushRecursive(t Transport, hash string) error {
	if err := t.PushObject(hash); err != nil {
		return err
	}

	objType, content, err := storage.ReadObject(hash)
	if err != nil {
		return err
	}

	if objType == "commit" {
		commit, err := objects.ParseCommit(content)
		if err != nil {
			return err
		}
		if err := pushRecursive(t, commit.TreeHash); err != nil {
			return err
		}
		for _, p := range commit.ParentHashes {
			if err := pushRecursive(t, p); err != nil {
				return err
			}
		}
	} else if objType == "tree" {
		tree, err := objects.ParseTree(content)
		if err != nil {
			return err
		}
		for _, entry := range tree.Entries {
			if err := pushRecursive(t, entry.Hash); err != nil {
				return err
			}
		}
	}

	return nil
}
