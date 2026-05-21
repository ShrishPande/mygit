package objects

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"

	"github.com/shrish/mygit/internal/storage"
)

// HashObject creates a blob object from a file, optionally writing it to the database.
func HashObject(filepath string, write bool) (string, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	if write {
		hash, err := storage.WriteObject("blob", content)
		if err != nil {
			return "", fmt.Errorf("failed to write blob object: %w", err)
		}
		return hash, nil
	}

	// If we're not writing, compute the hash
	header := fmt.Sprintf("blob %d\x00", len(content))
	store := append([]byte(header), content...)

	hasher := sha1.Sum(store)
	hashString := hex.EncodeToString(hasher[:])

	return hashString, nil
}