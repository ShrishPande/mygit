package refs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ReadHEAD returns the current target of HEAD. 
// It returns (branchName, commitHash, isDetached, error).
func ReadHEAD() (string, string, bool, error) {
	headPath := filepath.Join(".git", "HEAD")
	data, err := os.ReadFile(headPath)
	if err != nil {
		return "", "", false, fmt.Errorf("failed to read HEAD: %w", err)
	}
	
	content := strings.TrimSpace(string(data))
	
	if strings.HasPrefix(content, "ref: ") {
		refPath := strings.TrimPrefix(content, "ref: ")
		
		branchName := strings.TrimPrefix(refPath, "refs/heads/")
		
		// Resolve the ref to get the hash
		hash, err := ResolveBranch(branchName)
		if err != nil {
			// Branch might not exist yet (e.g., initial repo state)
			return branchName, "", false, nil
		}
		
		return branchName, hash, false, nil
	}
	
	// Detached HEAD
	return "", content, true, nil
}

// UpdateHEADBranch updates HEAD to point to a symbolic ref (branch).
func UpdateHEADBranch(branchName string) error {
	headPath := filepath.Join(".git", "HEAD")
	content := fmt.Sprintf("ref: refs/heads/%s\n", branchName)
	return os.WriteFile(headPath, []byte(content), 0644)
}

// UpdateHEADDetached updates HEAD to point directly to a commit hash.
func UpdateHEADDetached(hash string) error {
	headPath := filepath.Join(".git", "HEAD")
	return os.WriteFile(headPath, []byte(hash+"\n"), 0644)
}
