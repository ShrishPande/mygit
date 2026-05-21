package objects

import (
	"reflect"
	"testing"
)

func TestTreeEncodeDecode(t *testing.T) {
	tree := &Tree{
		Entries: []TreeEntry{
			{Mode: "100644", Name: "hello.txt", Hash: "95d09f2b10159347eece71399a7e2e907ea3df4f"},
			{Mode: "040000", Name: "src", Hash: "3c4e9cd789d88d8d89c1073707c3585e41b0e614"},
		},
	}

	// Test Encoding
	encoded, err := tree.Encode()
	if err != nil {
		t.Fatalf("Failed to encode tree: %v", err)
	}

	// Test Parsing
	parsedTree, err := ParseTree(encoded)
	if err != nil {
		t.Fatalf("Failed to parse tree: %v", err)
	}

	// Since ParseTree doesn't know about 040000 formatting explicitly (it takes exactly what's there),
	// and Encode doesn't pad or change it, they should match exactly.
	// However, Encode sorts by name, so we must sort the original slice before comparing
	// Wait, Encode sorts in place or modifies the slice.
	// Actually Encode sorts the slice in the original struct, so they should be identical.
	
	if len(parsedTree.Entries) != len(tree.Entries) {
		t.Fatalf("Expected %d entries, got %d", len(tree.Entries), len(parsedTree.Entries))
	}

	for i := range tree.Entries {
		if !reflect.DeepEqual(tree.Entries[i], parsedTree.Entries[i]) {
			t.Errorf("Mismatch at entry %d. Expected %+v, got %+v", i, tree.Entries[i], parsedTree.Entries[i])
		}
	}
}
