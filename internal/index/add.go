package index

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/shrish/mygit/internal/ignore"
	"github.com/shrish/mygit/internal/objects"
)

// Add stages a file or directory to the index.
func Add(path string) error {
	idx, err := Read()
	if err != nil {
		return fmt.Errorf("failed to read index: %w", err)
	}

	ign, err := ignore.LoadIgnore()
	if err != nil {
		return fmt.Errorf("failed to load .gitignore: %w", err)
	}

	err = filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}
		
		cleanPath := filepath.ToSlash(p)

		if ign.IsIgnored(cleanPath) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		
		if info.IsDir() {
			return nil
		}

		// Write blob object
		hashString, err := objects.HashObject(cleanPath, true)
		if err != nil {
			return fmt.Errorf("failed to hash object %s: %w", cleanPath, err)
		}

		hashBytes, err := objects.HexToBytes(hashString)
		if err != nil {
			return err
		}
		
		var hash [20]byte
		copy(hash[:], hashBytes)

		// Set up entry
		mode := uint32(0100644)
		if info.Mode()&0111 != 0 {
			mode = uint32(0100755)
		}
		
		newEntry := Entry{
			CtimeSeconds:     uint32(info.ModTime().Unix()),
			CtimeNanoseconds: uint32(info.ModTime().Nanosecond()),
			MtimeSeconds:     uint32(info.ModTime().Unix()),
			MtimeNanoseconds: uint32(info.ModTime().Nanosecond()),
			Dev:              0, // Zeroed out for portability initially
			Ino:              0,
			Mode:             mode,
			Uid:              0,
			Gid:              0,
			FileSize:         uint32(info.Size()),
			Hash:             hash,
			Flags:            uint16(len(cleanPath) & 0x0FFF),
			Name:             cleanPath,
		}

		// Find if exists, update or append
		found := false
		for i, entry := range idx.Entries {
			if entry.Name == cleanPath {
				idx.Entries[i] = newEntry
				found = true
				break
			}
		}
		
		if !found {
			idx.Entries = append(idx.Entries, newEntry)
		}
		
		return nil
	})

	if err != nil {
		return err
	}

	if err := idx.Write(); err != nil {
		return fmt.Errorf("failed to write index: %w", err)
	}

	return nil
}
