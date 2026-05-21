package pack

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"io"
	"os"
)

// Pack represents a Git .pack file.
type Pack struct {
	file *os.File
}

// OpenPack opens a packfile.
func OpenPack(path string) (*Pack, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	
	// Read header
	header := make([]byte, 12)
	if _, err := io.ReadFull(file, header); err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to read pack header: %w", err)
	}
	
	if string(header[0:4]) != "PACK" {
		file.Close()
		return nil, fmt.Errorf("invalid pack signature")
	}
	
	version := binary.BigEndian.Uint32(header[4:8])
	if version != 2 && version != 3 {
		file.Close()
		return nil, fmt.Errorf("unsupported pack version: %d", version)
	}
	
	return &Pack{file: file}, nil
}

// Close closes the underlying packfile.
func (p *Pack) Close() error {
	return p.file.Close()
}

// ObjectType represents the type of an object in a packfile.
type ObjectType int

const (
	OBJ_COMMIT    ObjectType = 1
	OBJ_TREE      ObjectType = 2
	OBJ_BLOB      ObjectType = 3
	OBJ_TAG       ObjectType = 4
	OBJ_OFS_DELTA ObjectType = 6
	OBJ_REF_DELTA ObjectType = 7
)

func (t ObjectType) String() string {
	switch t {
	case OBJ_COMMIT:
		return "commit"
	case OBJ_TREE:
		return "tree"
	case OBJ_BLOB:
		return "blob"
	case OBJ_TAG:
		return "tag"
	default:
		return "unknown"
	}
}

// ReadObject reads an object from a given offset.
func (p *Pack) ReadObject(offset int64) (string, []byte, error) {
	if _, err := p.file.Seek(offset, 0); err != nil {
		return "", nil, err
	}

	// Read header (type and size)
	var size int64
	var shift uint
	var b = make([]byte, 1)
	
	if _, err := p.file.Read(b); err != nil {
		return "", nil, err
	}
	
	objType := ObjectType((b[0] >> 4) & 7)
	size = int64(b[0] & 15)
	shift = 4
	
	for b[0]&0x80 != 0 {
		if _, err := p.file.Read(b); err != nil {
			return "", nil, err
		}
		size += int64(b[0]&0x7F) << shift
		shift += 7
	}
	
	if objType >= OBJ_COMMIT && objType <= OBJ_TAG {
		// Standard base object, just zlib inflate
		r, err := zlib.NewReader(p.file)
		if err != nil {
			return "", nil, fmt.Errorf("failed to initialize zlib: %w", err)
		}
		defer r.Close()
		
		data := make([]byte, size)
		if _, err := io.ReadFull(r, data); err != nil {
			return "", nil, fmt.Errorf("failed to read inflated data: %w", err)
		}
		return objType.String(), data, nil
	}
	
	if objType == OBJ_REF_DELTA {
		return "", nil, fmt.Errorf("REF_DELTA parsing requires base lookup which is not fully integrated")
	}
	
	if objType == OBJ_OFS_DELTA {
		// Read negative offset
		var baseOffset int64
		if _, err := p.file.Read(b); err != nil {
			return "", nil, err
		}
		baseOffset = int64(b[0] & 0x7F)
		for b[0]&0x80 != 0 {
			baseOffset++
			if _, err := p.file.Read(b); err != nil {
				return "", nil, err
			}
			baseOffset = (baseOffset << 7) + int64(b[0]&0x7F)
		}
		
		targetOffset := offset - baseOffset
		
		// Read delta data (zlib inflated)
		r, err := zlib.NewReader(p.file)
		if err != nil {
			return "", nil, err
		}
		
		var deltaBuf bytes.Buffer
		if _, err := io.Copy(&deltaBuf, r); err != nil {
			r.Close()
			return "", nil, err
		}
		r.Close()
		deltaData := deltaBuf.Bytes()
		
		// Save current offset so we can jump back
		currentPos, _ := p.file.Seek(0, io.SeekCurrent)
		
		// Recursively read the base object
		baseType, baseData, err := p.ReadObject(targetOffset)
		if err != nil {
			return "", nil, err
		}
		
		// Apply delta
		patchedData, err := ApplyDelta(baseData, deltaData)
		if err != nil {
			return "", nil, err
		}
		
		p.file.Seek(currentPos, 0)
		return baseType, patchedData, nil
	}
	
	return "", nil, fmt.Errorf("unsupported object type: %d", objType)
}
