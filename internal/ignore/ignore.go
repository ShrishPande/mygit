package ignore

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type Ignore struct {
	patterns []string
}

// LoadIgnore loads the .gitignore file if it exists.
func LoadIgnore() (*Ignore, error) {
	ign := &Ignore{}
	
	file, err := os.Open(".gitignore")
	if err != nil {
		if os.IsNotExist(err) {
			return ign, nil
		}
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			ign.patterns = append(ign.patterns, line)
		}
	}

	return ign, scanner.Err()
}

// IsIgnored returns true if the path matches any .gitignore pattern.
func (ign *Ignore) IsIgnored(path string) bool {
	for _, pattern := range ign.patterns {
		// Basic exact match or suffix match
		if path == pattern || strings.HasSuffix(path, "/"+pattern) {
			return true
		}
		
		// Glob match
		matched, _ := filepath.Match(pattern, path)
		if matched {
			return true
		}
		
		matchedBase, _ := filepath.Match(pattern, filepath.Base(path))
		if matchedBase {
			return true
		}
	}
	
	return false
}
