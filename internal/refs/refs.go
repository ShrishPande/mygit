package refs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CreateBranch creates a new branch pointing to the given commit hash.
func CreateBranch(name, hash string) error {
	refPath := filepath.Join(".git", "refs", "heads", name)
	
	// Check if branch exists
	if _, err := os.Stat(refPath); err == nil {
		return fmt.Errorf("branch '%s' already exists", name)
	}
	
	// Check if directories need to be created (e.g., branch 'feature/login')
	if err := os.MkdirAll(filepath.Dir(refPath), 0755); err != nil {
		return fmt.Errorf("failed to create branch directories: %w", err)
	}
	
	return os.WriteFile(refPath, []byte(hash+"\n"), 0644)
}

// UpdateBranch updates an existing branch or creates it.
func UpdateBranch(name, hash string) error {
	refPath := filepath.Join(".git", "refs", "heads", name)
	if err := os.MkdirAll(filepath.Dir(refPath), 0755); err != nil {
		return fmt.Errorf("failed to create branch directories: %w", err)
	}
	return os.WriteFile(refPath, []byte(hash+"\n"), 0644)
}

// DeleteBranch deletes a branch.
func DeleteBranch(name string) error {
	refPath := filepath.Join(".git", "refs", "heads", name)
	
	if err := os.Remove(refPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("branch '%s' not found", name)
		}
		return fmt.Errorf("failed to delete branch: %w", err)
	}
	
	return nil
}

// ListBranches lists all branches.
func ListBranches() ([]string, error) {
	headsDir := filepath.Join(".git", "refs", "heads")
	var branches []string
	
	err := filepath.Walk(headsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if !info.IsDir() {
			relPath, _ := filepath.Rel(headsDir, path)
			branches = append(branches, relPath)
		}
		return nil
	})
	
	if err != nil {
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}
	
	return branches, nil
}

// ResolveBranch returns the commit hash a branch points to.
func ResolveBranch(name string) (string, error) {
	refPath := filepath.Join(".git", "refs", "heads", name)
	
	data, err := os.ReadFile(refPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("branch '%s' not found", name)
		}
		return "", fmt.Errorf("failed to read branch ref: %w", err)
	}
	
	return strings.TrimSpace(string(data)), nil
}
