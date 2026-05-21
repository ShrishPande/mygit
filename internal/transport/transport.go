package transport

import (
	"fmt"
	"strings"
)

// Transport defines the interface for communicating with a remote repository.
// This architecture supports extensibility to HTTP/SSH smart protocols and packfiles in the future.
type Transport interface {
	// FetchRefs returns a map of branch/tag names to commit hashes from the remote.
	FetchRefs() (map[string]string, error)
	
	// FetchObject fetches a single object from the remote and writes it to local storage.
	// In a real implementation, this would negotiate and stream a packfile.
	FetchObject(hash string) error
	
	// PushObject sends a local object to the remote.
	PushObject(hash string) error
	
	// UpdateRemoteRef updates a reference on the remote.
	UpdateRemoteRef(refName, hash string) error
}

// GetTransport returns the appropriate transport implementation for the given URL.
func GetTransport(url string) (Transport, error) {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return nil, fmt.Errorf("HTTP transport not yet implemented")
	}
	if strings.HasPrefix(url, "git@") || strings.HasPrefix(url, "ssh://") {
		return nil, fmt.Errorf("SSH transport not yet implemented")
	}
	
	// Default to local filesystem transport
	return NewLocalTransport(url), nil
}
