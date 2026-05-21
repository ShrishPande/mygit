package transport

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type LocalTransport struct {
	RemotePath string
}

func NewLocalTransport(path string) *LocalTransport {
	return &LocalTransport{RemotePath: path}
}

func (l *LocalTransport) FetchRefs() (map[string]string, error) {
	refs := make(map[string]string)
	
	headsDir := filepath.Join(l.RemotePath, ".git", "refs", "heads")
	err := filepath.Walk(headsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		
		if !info.IsDir() {
			relPath, _ := filepath.Rel(headsDir, path)
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			refs[relPath] = strings.TrimSpace(string(data))
		}
		return nil
	})
	
	return refs, err
}

func (l *LocalTransport) FetchObject(hash string) error {
	dir := hash[:2]
	file := hash[2:]
	
	remoteObjPath := filepath.Join(l.RemotePath, ".git", "objects", dir, file)
	localObjDir := filepath.Join(".git", "objects", dir)
	localObjPath := filepath.Join(localObjDir, file)
	
	if _, err := os.Stat(localObjPath); err == nil {
		return nil
	}
	
	if err := os.MkdirAll(localObjDir, 0755); err != nil {
		return err
	}
	
	src, err := os.Open(remoteObjPath)
	if err != nil {
		return fmt.Errorf("failed to open remote object %s: %w", hash, err)
	}
	defer src.Close()
	
	dst, err := os.Create(localObjPath)
	if err != nil {
		return err
	}
	defer dst.Close()
	
	_, err = io.Copy(dst, src)
	return err
}

func (l *LocalTransport) PushObject(hash string) error {
	dir := hash[:2]
	file := hash[2:]
	
	localObjPath := filepath.Join(".git", "objects", dir, file)
	remoteObjDir := filepath.Join(l.RemotePath, ".git", "objects", dir)
	remoteObjPath := filepath.Join(remoteObjDir, file)
	
	if _, err := os.Stat(remoteObjPath); err == nil {
		return nil
	}
	
	if err := os.MkdirAll(remoteObjDir, 0755); err != nil {
		return err
	}
	
	src, err := os.Open(localObjPath)
	if err != nil {
		return err
	}
	defer src.Close()
	
	dst, err := os.Create(remoteObjPath)
	if err != nil {
		return err
	}
	defer dst.Close()
	
	_, err = io.Copy(dst, src)
	return err
}

func (l *LocalTransport) UpdateRemoteRef(refName, hash string) error {
	refPath := filepath.Join(l.RemotePath, ".git", "refs", "heads", refName)
	if err := os.MkdirAll(filepath.Dir(refPath), 0755); err != nil {
		return err
	}
	return os.WriteFile(refPath, []byte(hash+"\n"), 0644)
}
