package pack

import (
	"fmt"
)

// ApplyDelta applies a Git delta instruction sequence to a base byte slice.
func ApplyDelta(base, delta []byte) ([]byte, error) {
	deltaOffset := 0
	
	// Read base size (variable length)
	_, bytesRead := readVarInt(delta, deltaOffset)
	deltaOffset += bytesRead
	
	// Read expected patched size (variable length)
	expectedSize, bytesRead := readVarInt(delta, deltaOffset)
	deltaOffset += bytesRead
	
	patched := make([]byte, 0, expectedSize)
	
	for deltaOffset < len(delta) {
		cmd := delta[deltaOffset]
		deltaOffset++
		
		if cmd&0x80 != 0 {
			// Copy from base
			var offset uint32
			var size uint32
			
			if cmd&0x01 != 0 {
				offset |= uint32(delta[deltaOffset])
				deltaOffset++
			}
			if cmd&0x02 != 0 {
				offset |= uint32(delta[deltaOffset]) << 8
				deltaOffset++
			}
			if cmd&0x04 != 0 {
				offset |= uint32(delta[deltaOffset]) << 16
				deltaOffset++
			}
			if cmd&0x08 != 0 {
				offset |= uint32(delta[deltaOffset]) << 24
				deltaOffset++
			}
			
			if cmd&0x10 != 0 {
				size |= uint32(delta[deltaOffset])
				deltaOffset++
			}
			if cmd&0x20 != 0 {
				size |= uint32(delta[deltaOffset]) << 8
				deltaOffset++
			}
			if cmd&0x40 != 0 {
				size |= uint32(delta[deltaOffset]) << 16
				deltaOffset++
			}
			
			if size == 0 {
				size = 0x10000
			}
			
			if int(offset+size) > len(base) {
				return nil, fmt.Errorf("copy command out of bounds")
			}
			
			patched = append(patched, base[offset:offset+size]...)
		} else if cmd != 0 {
			// Insert from delta
			size := int(cmd)
			if deltaOffset+size > len(delta) {
				return nil, fmt.Errorf("insert command out of bounds")
			}
			
			patched = append(patched, delta[deltaOffset:deltaOffset+size]...)
			deltaOffset += size
		} else {
			return nil, fmt.Errorf("invalid delta command 0")
		}
	}
	
	if len(patched) != int(expectedSize) {
		return nil, fmt.Errorf("patched size mismatch: expected %d, got %d", expectedSize, len(patched))
	}
	
	return patched, nil
}

func readVarInt(data []byte, offset int) (uint64, int) {
	var val uint64
	var shift uint
	bytesRead := 0
	
	for {
		if offset+bytesRead >= len(data) {
			break
		}
		b := data[offset+bytesRead]
		val |= uint64(b&0x7F) << shift
		shift += 7
		bytesRead++
		
		if b&0x80 == 0 {
			break
		}
	}
	
	return val, bytesRead
}
