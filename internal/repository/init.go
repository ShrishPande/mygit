package repository

import (
	"fmt"
	"os"
	"path/filepath"
)

func Init() error {
	gitDir := ".git"
	
	// Check if already initialized
	if _, err := os.Stat(gitDir); err == nil {
		fmt.Println("Reinitialized existing Git repository")
		// We still proceed to ensure all directories exist
	} else if !os.IsNotExist(err) {
		return err
	}

	dirs := []string{
		gitDir,
		filepath.Join(gitDir, "objects"),
		filepath.Join(gitDir, "objects", "info"),
		filepath.Join(gitDir, "objects", "pack"),
		filepath.Join(gitDir, "refs"),
		filepath.Join(gitDir, "refs", "heads"),
		filepath.Join(gitDir, "refs", "tags"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Create HEAD file
	headPath := filepath.Join(gitDir, "HEAD")
	if _, err := os.Stat(headPath); os.IsNotExist(err) {
		headContent := []byte("ref: refs/heads/main\n")
		if err := os.WriteFile(headPath, headContent, 0644); err != nil {
			return fmt.Errorf("failed to write HEAD file: %w", err)
		}
	}

	fmt.Println("Initialized empty Git repository")
	return nil
}