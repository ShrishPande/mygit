package merge

import (
	"fmt"

	"github.com/shrish/mygit/internal/objects"
	"github.com/shrish/mygit/internal/storage"
)

// FindLCA finds the lowest common ancestor of two commits in the DAG.
func FindLCA(hashA, hashB string) (string, error) {
	visitedA := make(map[string]bool)
	visitedB := make(map[string]bool)

	queueA := []string{hashA}
	queueB := []string{hashB}

	for len(queueA) > 0 || len(queueB) > 0 {
		if len(queueA) > 0 {
			curr := queueA[0]
			queueA = queueA[1:]
			visitedA[curr] = true

			if visitedB[curr] {
				return curr, nil
			}

			parents, err := getParents(curr)
			if err != nil {
				return "", err
			}
			queueA = append(queueA, parents...)
		}

		if len(queueB) > 0 {
			curr := queueB[0]
			queueB = queueB[1:]
			visitedB[curr] = true

			if visitedA[curr] {
				return curr, nil
			}

			parents, err := getParents(curr)
			if err != nil {
				return "", err
			}
			queueB = append(queueB, parents...)
		}
	}

	return "", fmt.Errorf("no common ancestor found")
}

func getParents(commitHash string) ([]string, error) {
	objType, content, err := storage.ReadObject(commitHash)
	if err != nil {
		return nil, fmt.Errorf("failed to read commit %s: %w", commitHash, err)
	}
	if objType != "commit" {
		return nil, fmt.Errorf("expected commit, got %s", objType)
	}

	commit, err := objects.ParseCommit(content)
	if err != nil {
		return nil, err
	}

	return commit.ParentHashes, nil
}

// MergeFiles does a simplified 3-way merge.
// If both a and b modified the base differently, it generates a conflict marker.
func MergeFiles(base, a, b string) (string, bool) {
	if a == b {
		return a, false
	}
	if base == a {
		return b, false
	}
	if base == b {
		return a, false
	}

	// Conflict
	conflict := fmt.Sprintf("<<<<<<< HEAD\n%s=======\n%s>>>>>>> TARGET\n", a, b)
	return conflict, true
}
