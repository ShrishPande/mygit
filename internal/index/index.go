package index

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// Entry represents a single file entry in the Git index.
type Entry struct {
	CtimeSeconds     uint32
	CtimeNanoseconds uint32
	MtimeSeconds     uint32
	MtimeNanoseconds uint32
	Dev              uint32
	Ino              uint32
	Mode             uint32
	Uid              uint32
	Gid              uint32
	FileSize         uint32
	Hash             [20]byte // Raw bytes of SHA-1
	Flags            uint16
	Name             string
}

// Index represents the Git index (.git/index) structure.
type Index struct {
	Version uint32
	Entries []Entry
}

// Read reads and parses the .git/index file.
func Read() (*Index, error) {
	indexPath := filepath.Join(".git", "index")
	
	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		// Index doesn't exist yet, return an empty one
		return &Index{Version: 2, Entries: []Entry{}}, nil
	}

	data, err := os.ReadFile(indexPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read index: %w", err)
	}

	if len(data) < 12+20 { // 12-byte header + 20-byte sha1
		return nil, fmt.Errorf("index file too small")
	}

	// Verify header signature
	if string(data[0:4]) != "DIRC" {
		return nil, fmt.Errorf("invalid index signature")
	}

	version := binary.BigEndian.Uint32(data[4:8])
	if version != 2 {
		return nil, fmt.Errorf("unsupported index version: %d", version)
	}

	entryCount := binary.BigEndian.Uint32(data[8:12])
	
	// Checksum validation
	hasher := sha1.Sum(data[:len(data)-20])
	if !bytes.Equal(hasher[:], data[len(data)-20:]) {
		return nil, fmt.Errorf("index checksum mismatch")
	}

	idx := &Index{
		Version: version,
		Entries: make([]Entry, 0, entryCount),
	}

	offset := 12
	for i := uint32(0); i < entryCount; i++ {
		entryEndOffset := parseEntry(data, offset, idx)
		offset = entryEndOffset
	}

	return idx, nil
}

func parseEntry(data []byte, offset int, idx *Index) int {
	entry := Entry{}
	
	entry.CtimeSeconds = binary.BigEndian.Uint32(data[offset : offset+4])
	entry.CtimeNanoseconds = binary.BigEndian.Uint32(data[offset+4 : offset+8])
	entry.MtimeSeconds = binary.BigEndian.Uint32(data[offset+8 : offset+12])
	entry.MtimeNanoseconds = binary.BigEndian.Uint32(data[offset+12 : offset+16])
	entry.Dev = binary.BigEndian.Uint32(data[offset+16 : offset+20])
	entry.Ino = binary.BigEndian.Uint32(data[offset+20 : offset+24])
	entry.Mode = binary.BigEndian.Uint32(data[offset+24 : offset+28])
	entry.Uid = binary.BigEndian.Uint32(data[offset+28 : offset+32])
	entry.Gid = binary.BigEndian.Uint32(data[offset+32 : offset+36])
	entry.FileSize = binary.BigEndian.Uint32(data[offset+36 : offset+40])
	
	copy(entry.Hash[:], data[offset+40:offset+60])
	entry.Flags = binary.BigEndian.Uint16(data[offset+60 : offset+62])
	
	nameOffset := offset + 62
	
	// Read name until null byte or nameLength
	nullIndex := bytes.IndexByte(data[nameOffset:], 0)
	entry.Name = string(data[nameOffset : nameOffset+nullIndex])
	
	idx.Entries = append(idx.Entries, entry)
	
	// Entry is padded to a multiple of 8 bytes
	entrySize := 62 + nullIndex + 1 // +1 for the null byte
	padding := 8 - (entrySize % 8)
	if padding == 8 {
		padding = 0
	}
	if entrySize%8 != 0 { // Git version 2 paddings logic
        padding = 8 - (entrySize % 8)
    } else {
		padding = 8 // In version 2, if perfectly aligned, another 8 byte pad is added (usually)
	}

	// Simplified: just advance until the next non-null byte (wait, it's strictly multiple of 8 from the start of the entry)
	actualEntrySize := 62 + len(entry.Name)
	padBytes := 8 - (actualEntrySize % 8)
	
	return offset + actualEntrySize + padBytes
}

// Write writes the current index state to .git/index.
func (idx *Index) Write() error {
	// Sort entries by name first
	sort.Slice(idx.Entries, func(i, j int) bool {
		return idx.Entries[i].Name < idx.Entries[j].Name
	})

	var buf bytes.Buffer
	
	// 12-byte header
	buf.WriteString("DIRC")
	binary.Write(&buf, binary.BigEndian, idx.Version)
	binary.Write(&buf, binary.BigEndian, uint32(len(idx.Entries)))
	
	for _, entry := range idx.Entries {
		binary.Write(&buf, binary.BigEndian, entry.CtimeSeconds)
		binary.Write(&buf, binary.BigEndian, entry.CtimeNanoseconds)
		binary.Write(&buf, binary.BigEndian, entry.MtimeSeconds)
		binary.Write(&buf, binary.BigEndian, entry.MtimeNanoseconds)
		binary.Write(&buf, binary.BigEndian, entry.Dev)
		binary.Write(&buf, binary.BigEndian, entry.Ino)
		binary.Write(&buf, binary.BigEndian, entry.Mode)
		binary.Write(&buf, binary.BigEndian, entry.Uid)
		binary.Write(&buf, binary.BigEndian, entry.Gid)
		binary.Write(&buf, binary.BigEndian, entry.FileSize)
		
		buf.Write(entry.Hash[:])
		
		nameLen := len(entry.Name)
		flags := uint16(nameLen & 0x0FFF)
		binary.Write(&buf, binary.BigEndian, flags)
		
		buf.WriteString(entry.Name)
		
		actualEntrySize := 62 + nameLen
		padBytes := 8 - (actualEntrySize % 8)
		
		buf.Write(make([]byte, padBytes))
	}
	
	hasher := sha1.Sum(buf.Bytes())
	buf.Write(hasher[:])
	
	indexPath := filepath.Join(".git", "index")
	
	// Write atomic
	tempFile, err := os.CreateTemp(".git", "index_tmp_")
	if err != nil {
		return err
	}
	defer os.Remove(tempFile.Name())
	
	if _, err := io.Copy(tempFile, &buf); err != nil {
		tempFile.Close()
		return err
	}
	
	tempFile.Close()
	return os.Rename(tempFile.Name(), indexPath)
}
