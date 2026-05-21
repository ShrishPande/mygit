package storage

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"

	"github.com/shrish/mygit/internal/pack"
)

// WriteObject writes an object to the Git database and returns its SHA-1 hash.
func WriteObject(objType string, content []byte) (string, error) {
	// Construct the object header: "<type> <size>\0"
	header := fmt.Sprintf("%s %d\x00", objType, len(content))
	
	// Combine header and content
	store := append([]byte(header), content...)
	
	// Compute SHA-1 hash
	hasher := sha1.Sum(store)
	hashString := hex.EncodeToString(hasher[:])
	
	// Determine storage path
	dir := filepath.Join(".git", "objects", hashString[:2])
	objectPath := filepath.Join(dir, hashString[2:])
	
	// Check if object already exists
	if _, err := os.Stat(objectPath); err == nil {
		// Object exists, no need to overwrite
		return hashString, nil
	}
	
	// Create directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create object directory: %w", err)
	}
	
	// Write object to a temporary file first, then rename (atomic write)
	tempFile, err := os.CreateTemp(dir, "tmp_obj_")
	if err != nil {
		return "", fmt.Errorf("failed to create temp object file: %w", err)
	}
	tempName := tempFile.Name()
	
	// Make sure to clean up temp file if something goes wrong before rename
	defer os.Remove(tempName)
	
	writer := zlib.NewWriter(tempFile)
	if _, err := writer.Write(store); err != nil {
		tempFile.Close()
		return "", fmt.Errorf("failed to compress object: %w", err)
	}
	
	if err := writer.Close(); err != nil {
		tempFile.Close()
		return "", fmt.Errorf("failed to close zlib writer: %w", err)
	}
	
	if err := tempFile.Close(); err != nil {
		return "", fmt.Errorf("failed to close temp object file: %w", err)
	}
	
	// Atomically rename to final object path
	if err := os.Rename(tempName, objectPath); err != nil {
		return "", fmt.Errorf("failed to write object file: %w", err)
	}
	
	return hashString, nil
}

// ReadObject reads a Git object from the database by its SHA-1 hash.
// It returns the object type and its content (without the header).
func ReadObject(hash string) (string, []byte, error) {
	if len(hash) != 40 {
		return "", nil, fmt.Errorf("invalid hash length: %d", len(hash))
	}
	
	dir := hash[:2]
	file := hash[2:]
	objectPath := filepath.Join(".git", "objects", dir, file)
	
	objectFile, err := os.Open(objectPath)
	if err != nil {
		if os.IsNotExist(err) {
			return findInPackfiles(hash)
		}
		return "", nil, fmt.Errorf("failed to open object file: %w", err)
	}
	defer objectFile.Close()
	
	zlibReader, err := zlib.NewReader(objectFile)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create zlib reader: %w", err)
	}
	defer zlibReader.Close()
	
	data, err := io.ReadAll(zlibReader)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read object data: %w", err)
	}
	
	nullIndex := bytes.IndexByte(data, 0)
	if nullIndex == -1 {
		return "", nil, fmt.Errorf("invalid git object: missing null byte")
	}
	
	header := data[:nullIndex]
	content := data[nullIndex+1:]
	
	// Parse the header "<type> <size>"
	parts := bytes.SplitN(header, []byte(" "), 2)
	if len(parts) != 2 {
		return "", nil, fmt.Errorf("invalid git object header format")
	}
	
	objType := string(parts[0])
	sizeStr := string(parts[1])
	size, err := strconv.Atoi(sizeStr)
	if err != nil {
		return "", nil, fmt.Errorf("invalid object size: %w", err)
	}
	
	if size != len(content) {
		return "", nil, fmt.Errorf("object size mismatch: expected %d, got %d", size, len(content))
	}
	
	return objType, content, nil
}

func findInPackfiles(hash string) (string, []byte, error) {
	packDir := filepath.Join(".git", "objects", "pack")
	entries, err := os.ReadDir(packDir)
	if err != nil {
		return "", nil, fmt.Errorf("object %s not found (and pack dir unreadable): %w", hash, err)
	}

	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".idx" {
			idxPath := filepath.Join(packDir, entry.Name())
			
			idx, err := pack.ReadIndex(idxPath)
			if err != nil {
				continue
			}
			
			if offset, ok := idx.Offsets[hash]; ok {
				packPath := idxPath[:len(idxPath)-4] + ".pack"
				
				p, err := pack.OpenPack(packPath)
				if err != nil {
					return "", nil, err
				}
				defer p.Close()
				
				return p.ReadObject(offset)
			}
		}
	}
	
	return "", nil, fmt.Errorf("object %s not found in loose objects or packfiles", hash)
}
