package pack

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
)

// Index represents a parsed Git .idx file (Version 2).
type Index struct {
	Hashes  []string
	Offsets map[string]int64
}

// ReadIndex parses a .idx file.
func ReadIndex(path string) (*Index, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if len(data) < 8 {
		return nil, fmt.Errorf("idx file too short")
	}

	// Verify magic and version
	if !bytes.Equal(data[0:4], []byte{255, 't', 'O', 'c'}) {
		return nil, fmt.Errorf("invalid idx magic number")
	}

	version := binary.BigEndian.Uint32(data[4:8])
	if version != 2 {
		return nil, fmt.Errorf("unsupported idx version: %d", version)
	}

	// Read fanout table (256 * 4 bytes)
	offset := 8
	if len(data) < offset+256*4 {
		return nil, fmt.Errorf("idx file truncated at fanout")
	}

	// The last entry of fanout table tells us total number of objects
	totalObjects := binary.BigEndian.Uint32(data[offset+255*4 : offset+256*4])
	offset += 256 * 4

	// Read hashes (totalObjects * 20 bytes)
	if len(data) < offset+int(totalObjects)*20 {
		return nil, fmt.Errorf("idx file truncated at hashes")
	}

	hashes := make([]string, totalObjects)
	for i := uint32(0); i < totalObjects; i++ {
		hash := fmt.Sprintf("%x", data[offset:offset+20])
		hashes[i] = hash
		offset += 20
	}

	// Skip CRCs (totalObjects * 4 bytes)
	offset += int(totalObjects) * 4

	// Read offsets (totalObjects * 4 bytes)
	offsets := make(map[string]int64)
	for i := uint32(0); i < totalObjects; i++ {
		packOffset := binary.BigEndian.Uint32(data[offset : offset+4])
		
		// If the most significant bit is set, it's an index into the 64-bit table.
		// For a simplified version, we only support packs < 2GB (31-bit offsets)
		if packOffset&0x80000000 != 0 {
			return nil, fmt.Errorf("64-bit packfile offsets not supported yet")
		}
		
		offsets[hashes[i]] = int64(packOffset)
		offset += 4
	}

	return &Index{
		Hashes:  hashes,
		Offsets: offsets,
	}, nil
}
