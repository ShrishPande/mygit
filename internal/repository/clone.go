package repository

import (
	"fmt"
	"os"

	"github.com/shrish/mygit/internal/refs"
	"github.com/shrish/mygit/internal/transport"
	"github.com/shrish/mygit/internal/workingtree"
)

// Clone clones a repository from a URL into the target directory.
func Clone(url, targetDir string) error {
	// 1. Create target directory and initialize repo
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	// We change directory so our standard functions (which assume we are at root) work correctly.
	originalDir, err := os.Getwd()
	if err != nil {
		return err
	}
	
	if err := os.Chdir(targetDir); err != nil {
		return fmt.Errorf("failed to chdir to target: %w", err)
	}
	defer os.Chdir(originalDir)

	if err := Init(); err != nil {
		return fmt.Errorf("failed to init repository: %w", err)
	}

	// 2. Fetch all objects from remote main branch
	err = transport.Fetch(url, "main")
	if err != nil {
		// It's possible the remote is completely empty, let's just warn and exit successfully
		fmt.Printf("Warning: fetch failed: %v\n", err)
		return nil
	}

	// 3. Update local ref to match remote
	t, _ := transport.GetTransport(url)
	remoteRefs, err := t.FetchRefs()
	if err != nil {
		return err
	}
	
	mainHash, exists := remoteRefs["main"]
	if !exists {
		fmt.Println("Warning: Remote has no main branch, skipping checkout.")
		return nil
	}
	
	if err := refs.CreateBranch("main", mainHash); err != nil {
		return err
	}

	// 4. Checkout main
	if err := workingtree.Checkout("main"); err != nil {
		return fmt.Errorf("failed to checkout main: %w", err)
	}

	fmt.Printf("Cloned '%s' into '%s'.\n", url, targetDir)
	return nil
}
