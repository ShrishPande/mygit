package tree

import (
	"fmt"
	
	"github.com/shrish/mygit/internal/objects"
	"github.com/shrish/mygit/internal/storage"
)

// List reads a tree object and prints its entries (like git ls-tree).
func List(hash string, recursive bool, prefix string) error {
	objType, content, err := storage.ReadObject(hash)
	if err != nil {
		return fmt.Errorf("failed to read object: %w", err)
	}
	
	if objType != "tree" {
		return fmt.Errorf("object is not a tree: %s", objType)
	}
	
	treeObj, err := objects.ParseTree(content)
	if err != nil {
		return fmt.Errorf("failed to parse tree: %w", err)
	}
	
	for _, entry := range treeObj.Entries {
		entryType := "blob"
		if entry.Mode == "40000" {
			entryType = "tree"
			// Format correctly, git uses 040000 for trees usually
			entry.Mode = "040000"
		} else if entry.Mode == "100755" || entry.Mode == "100644" {
			entryType = "blob"
		}
		
		// Print format: <mode> <type> <hash>\t<name>
		fullPath := entry.Name
		if prefix != "" {
			fullPath = prefix + "/" + entry.Name
		}
		
		fmt.Printf("%06s %s %s\t%s\n", entry.Mode, entryType, entry.Hash, fullPath)
		
		if recursive && entryType == "tree" {
			if err := List(entry.Hash, true, fullPath); err != nil {
				return err
			}
		}
	}
	
	return nil
}
