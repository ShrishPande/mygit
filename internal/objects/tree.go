package objects

import (
	"bytes"
	"fmt"
	"sort"
)

// TreeEntry represents a single entry in a Git tree object.
type TreeEntry struct {
	Mode string
	Name string
	Hash string // Hex string representation
}

// Tree represents a Git tree object containing multiple entries.
type Tree struct {
	Entries []TreeEntry
}

// Encode converts the Tree object into its binary Git representation.
func (t *Tree) Encode() ([]byte, error) {
	// Sort entries by name
	sort.Slice(t.Entries, func(i, j int) bool {
		return t.Entries[i].Name < t.Entries[j].Name
	})

	var buf bytes.Buffer
	for _, entry := range t.Entries {
		hashBytes, err := HexToBytes(entry.Hash)
		if err != nil {
			return nil, fmt.Errorf("invalid hash for %s: %w", entry.Name, err)
		}
		
		// Format: <mode> <name>\0<20-byte-sha1>
		entryStr := fmt.Sprintf("%s %s\x00", entry.Mode, entry.Name)
		buf.Write([]byte(entryStr))
		buf.Write(hashBytes)
	}

	return buf.Bytes(), nil
}

// ParseTree parses the binary content of a tree object into a Tree struct.
func ParseTree(content []byte) (*Tree, error) {
	var tree Tree
	
	for len(content) > 0 {
		spaceIndex := bytes.IndexByte(content, ' ')
		if spaceIndex == -1 {
			return nil, fmt.Errorf("invalid tree entry: no space found")
		}
		
		mode := string(content[:spaceIndex])
		content = content[spaceIndex+1:]
		
		nullIndex := bytes.IndexByte(content, 0)
		if nullIndex == -1 {
			return nil, fmt.Errorf("invalid tree entry: no null byte found")
		}
		
		name := string(content[:nullIndex])
		content = content[nullIndex+1:]
		
		if len(content) < 20 {
			return nil, fmt.Errorf("invalid tree entry: missing hash bytes")
		}
		
		hashBytes := content[:20]
		hash := fmt.Sprintf("%x", hashBytes) // Encode bytes to hex string
		
		content = content[20:]
		
		tree.Entries = append(tree.Entries, TreeEntry{
			Mode: mode,
			Name: name,
			Hash: hash,
		})
	}
	
	return &tree, nil
}