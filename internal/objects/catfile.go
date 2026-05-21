package objects

import (
	"fmt"
	
	"github.com/shrish/mygit/internal/storage"
)

// CatFile displays object information or contents based on the given flag.
func CatFile(flag string, hash string) error {
	objType, content, err := storage.ReadObject(hash)
	if err != nil {
		return fmt.Errorf("failed to read object: %w", err)
	}

	switch flag {
	case "-t":
		fmt.Println(objType)
	case "-s":
		fmt.Println(len(content))
	case "-p":
		// Pretty-print the content. For blobs, this is just the content.
		// For trees and commits, we should ideally format them, but for Phase 1,
		// just printing the raw string for blob is acceptable, as trees will need special parsing later.
		if objType == "blob" {
			fmt.Print(string(content))
		} else if objType == "tree" {
			// A basic fallback if someone tries to -p a tree before we implement ls-tree inside cat-file
			fmt.Print(string(content))
		} else if objType == "commit" {
			fmt.Print(string(content))
		} else {
			fmt.Print(string(content))
		}
	default:
		return fmt.Errorf("unknown flag: %s", flag)
	}

	return nil
}