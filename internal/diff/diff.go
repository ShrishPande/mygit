package diff

import (
	"fmt"
	"os"
	"strings"

	"github.com/shrish/mygit/internal/index"
	"github.com/shrish/mygit/internal/storage"
)

// Edit represents a single diff edit operation.
type Edit struct {
	Type int // 0 = Equal, -1 = Delete, 1 = Insert
	Text string
}

// Diff compares the working directory against the index.
func CompareWorkingTreeToIndex() error {
	idx, err := index.Read()
	if err != nil {
		return fmt.Errorf("failed to read index: %w", err)
	}

	for _, entry := range idx.Entries {
		workingContentBytes, err := os.ReadFile(entry.Name)
		if err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("Deleted: %s\n", entry.Name)
			}
			continue
		}
		workingContent := string(workingContentBytes)

		hashStr := fmt.Sprintf("%x", entry.Hash)
		objType, indexContentBytes, err := storage.ReadObject(hashStr)
		if err != nil || objType != "blob" {
			continue // skip if we can't read the blob
		}
		indexContent := string(indexContentBytes)

		if workingContent != indexContent {
			fmt.Printf("diff --git a/%s b/%s\n", entry.Name, entry.Name)
			edits := MyersDiff(indexContent, workingContent)
			printEdits(edits)
			fmt.Println()
		}
	}

	return nil
}

func printEdits(edits []Edit) {
	for _, e := range edits {
		if e.Type == 0 {
			fmt.Printf("  %s\n", e.Text)
		} else if e.Type == -1 {
			fmt.Printf("\033[31m-%s\033[0m\n", e.Text)
		} else if e.Type == 1 {
			fmt.Printf("\033[32m+%s\033[0m\n", e.Text)
		}
	}
}

// MyersDiff computes the shortest edit script between text A and text B.
func MyersDiff(a, b string) []Edit {
	linesA := strings.Split(a, "\n")
	if len(linesA) > 0 && linesA[len(linesA)-1] == "" {
		linesA = linesA[:len(linesA)-1]
	}
	linesB := strings.Split(b, "\n")
	if len(linesB) > 0 && linesB[len(linesB)-1] == "" {
		linesB = linesB[:len(linesB)-1]
	}

	N := len(linesA)
	M := len(linesB)
	MAX := N + M

	if N == 0 && M == 0 {
		return nil
	}

	v := make([]int, 2*MAX+1)
	v[MAX+1] = 0

	var trace [][]int

	for d := 0; d <= MAX; d++ {
		traceRow := make([]int, len(v))
		copy(traceRow, v)
		trace = append(trace, traceRow)

		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[MAX+k-1] < v[MAX+k+1]) {
				x = v[MAX+k+1]
			} else {
				x = v[MAX+k-1] + 1
			}
			y := x - k

			for x < N && y < M && linesA[x] == linesB[y] {
				x++
				y++
			}
			v[MAX+k] = x

			if x >= N && y >= M {
				return backtrack(trace, linesA, linesB, N, M, MAX)
			}
		}
	}
	return nil
}

func backtrack(trace [][]int, linesA, linesB []string, N, M, MAX int) []Edit {
	var edits []Edit
	x, y := N, M

	for d := len(trace) - 1; d >= 0 && (x > 0 || y > 0); d-- {
		v := trace[d]
		k := x - y

		var prevK int
		if k == -d || (k != d && v[MAX+k-1] < v[MAX+k+1]) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}

		prevX := v[MAX+prevK]
		prevY := prevX - prevK

		for x > prevX && y > prevY {
			edits = append(edits, Edit{Type: 0, Text: linesA[x-1]})
			x--
			y--
		}

		if d > 0 {
			if x == prevX {
				edits = append(edits, Edit{Type: 1, Text: linesB[prevY]})
				y--
			} else {
				edits = append(edits, Edit{Type: -1, Text: linesA[prevX]})
				x--
			}
		}
	}

	// Reverse edits
	for i, j := 0, len(edits)-1; i < j; i, j = i+1, j-1 {
		edits[i], edits[j] = edits[j], edits[i]
	}

	return edits
}
