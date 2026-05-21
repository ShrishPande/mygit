package objects

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestHashObjectCompute(t *testing.T) {
	// Create a temp file
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.txt")
	content := []byte("hello world")
	if err := os.WriteFile(filePath, content, 0644); err != nil {
		t.Fatal(err)
	}

	// Compute expected hash manually
	header := fmt.Sprintf("blob %d\x00", len(content))
	store := append([]byte(header), content...)
	hasher := sha1.Sum(store)
	expectedHash := hex.EncodeToString(hasher[:])

	// Call our function with write=false
	hash, err := HashObject(filePath, false)
	if err != nil {
		t.Fatalf("HashObject failed: %v", err)
	}

	if hash != expectedHash {
		t.Errorf("Expected hash %s, got %s", expectedHash, hash)
	}
}
