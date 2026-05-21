package commit

import (
	"fmt"

	"github.com/shrish/mygit/internal/index"
	"github.com/shrish/mygit/internal/refs"
	"github.com/shrish/mygit/internal/tree"
)

// Commit handles the high-level 'mygit commit' command.
func Commit(message string) error {
	idx, err := index.Read()
	if err != nil {
		return fmt.Errorf("failed to read index: %w", err)
	}
	if len(idx.Entries) == 0 {
		return fmt.Errorf("nothing to commit (empty index)")
	}

	treeHash, err := tree.Write(".")
	if err != nil {
		return fmt.Errorf("failed to write tree: %w", err)
	}

	_, headHash, _, err := refs.ReadHEAD()
	var parents []string
	if err == nil && headHash != "" {
		parents = append(parents, headHash)
	}

	commitHash, err := Write(treeHash, parents, message)
	if err != nil {
		return fmt.Errorf("failed to write commit: %w", err)
	}

	branchName, _, detached, err := refs.ReadHEAD()
	if err != nil {
		return err
	}
	
	if detached {
		err = refs.UpdateHEADDetached(commitHash)
	} else {
		err = refs.UpdateBranch(branchName, commitHash)
	}
	
	if err != nil {
		return fmt.Errorf("failed to update HEAD/ref: %w", err)
	}

	fmt.Printf("[%s] %s\n", commitHash[:7], message)
	return nil
}
