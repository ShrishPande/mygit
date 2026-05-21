package objects

import (
	"bytes"
	"fmt"
	"strings"
)

// Commit represents a Git commit object.
type Commit struct {
	TreeHash      string
	ParentHashes  []string
	Author        string
	AuthorTime    string
	Committer     string
	CommitterTime string
	Message       string
}

// Encode converts the Commit object into its binary Git representation.
func (c *Commit) Encode() ([]byte, error) {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("tree %s\n", c.TreeHash))
	
	for _, parent := range c.ParentHashes {
		buf.WriteString(fmt.Sprintf("parent %s\n", parent))
	}
	
	// Assuming Author and Committer strings include the name, email, time and timezone for simplicity.
	// E.g., "John Doe <john@example.com> 1600000000 +0000"
	buf.WriteString(fmt.Sprintf("author %s\n", c.Author))
	buf.WriteString(fmt.Sprintf("committer %s\n", c.Committer))
	
	buf.WriteString("\n")
	buf.WriteString(c.Message)
	buf.WriteString("\n")

	return buf.Bytes(), nil
}

// ParseCommit parses the binary content of a commit object into a Commit struct.
func ParseCommit(content []byte) (*Commit, error) {
	var commit Commit
	lines := strings.Split(string(content), "\n")
	
	inMessage := false
	var messageLines []string
	
	for _, line := range lines {
		if inMessage {
			messageLines = append(messageLines, line)
			continue
		}
		
		if line == "" {
			inMessage = true
			continue
		}
		
		parts := strings.SplitN(line, " ", 2)
		if len(parts) != 2 {
			continue // Skip malformed headers
		}
		
		key := parts[0]
		value := parts[1]
		
		switch key {
		case "tree":
			commit.TreeHash = value
		case "parent":
			commit.ParentHashes = append(commit.ParentHashes, value)
		case "author":
			commit.Author = value
		case "committer":
			commit.Committer = value
		}
	}
	
	// Join message lines, excluding the trailing newline if any
	commit.Message = strings.TrimSuffix(strings.Join(messageLines, "\n"), "\n")
	
	return &commit, nil
}
