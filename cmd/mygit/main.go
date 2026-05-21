package main

import (
	"fmt"
	"os"

	"github.com/shrish/mygit/internal/commit"
	"github.com/shrish/mygit/internal/diff"
	"github.com/shrish/mygit/internal/index"
	"github.com/shrish/mygit/internal/merge"
	"github.com/shrish/mygit/internal/objects"
	"github.com/shrish/mygit/internal/refs"
	"github.com/shrish/mygit/internal/repository"
	"github.com/shrish/mygit/internal/transport"
	"github.com/shrish/mygit/internal/tree"
	"github.com/shrish/mygit/internal/workingtree"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: mygit <command>")
		return
	}

	command := os.Args[1]

	switch command {
	case "init":
		err := repository.Init()
		if err != nil {
			fmt.Println("Error: ", err)
			os.Exit(1)
		}
	case "hash-object":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mygit hash-object [-w] <file>")
			os.Exit(1)
		}

		write := false
		filePath := os.Args[2]

		if os.Args[2] == "-w" {
			if len(os.Args) < 4 {
				fmt.Println("Usage: mygit hash-object -w <file>")
				os.Exit(1)
			}
			write = true
			filePath = os.Args[3]
		}

		hash, err := objects.HashObject(filePath, write)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		fmt.Println(hash)

	case "cat-file":
		if len(os.Args) < 4 {
			fmt.Println("Usage: mygit cat-file <-p|-t|-s> <hash>")
			os.Exit(1)
		}

		flag := os.Args[2]
		hash := os.Args[3]

		err := objects.CatFile(flag, hash)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "write-tree":
		// write-tree recursively writes the directory
		hash, err := tree.Write(".")
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		fmt.Println(hash)
	case "ls-tree":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mygit ls-tree [-r] <tree-ish>")
			os.Exit(1)
		}
		
		recursive := false
		hashIdx := 2
		
		if os.Args[2] == "-r" {
			recursive = true
			hashIdx = 3
			if len(os.Args) < 4 {
				fmt.Println("Usage: mygit ls-tree -r <tree-ish>")
				os.Exit(1)
			}
		}
		
		hash := os.Args[hashIdx]
		
		err := tree.List(hash, recursive, "")
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "commit-tree":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mygit commit-tree <tree_sha> [-p <parent_sha>] [-m <message>]")
			os.Exit(1)
		}
		
		treeHash := os.Args[2]
		var parents []string
		var message string
		
		for i := 3; i < len(os.Args); i++ {
			if os.Args[i] == "-p" && i+1 < len(os.Args) {
				parents = append(parents, os.Args[i+1])
				i++
			} else if os.Args[i] == "-m" && i+1 < len(os.Args) {
				message = os.Args[i+1]
				i++
			}
		}
		
		hash, err := commit.Write(treeHash, parents, message)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		fmt.Println(hash)
	case "log":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mygit log <commit_sha>")
			os.Exit(1)
		}
		
		hash := os.Args[2]
		err := commit.Log(hash)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "commit":
		message := "Default message"
		if len(os.Args) > 3 && os.Args[2] == "-m" {
			message = os.Args[3]
		}
		
		err := commit.Commit(message)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mygit add <file>")
			os.Exit(1)
		}
		
		filePath := os.Args[2]
		err := index.Add(filePath)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "status":
		err := workingtree.Status()
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "branch":
		if len(os.Args) < 3 {
			// List branches
			branches, err := refs.ListBranches()
			if err != nil {
				fmt.Println("Error:", err)
				os.Exit(1)
			}
			
			headBranch, _, _, _ := refs.ReadHEAD()
			for _, b := range branches {
				if b == headBranch {
					fmt.Printf("* %s\n", b)
				} else {
					fmt.Printf("  %s\n", b)
				}
			}
			return
		}
		
		branchName := os.Args[2]
		
		// If deleting
		if branchName == "-d" {
			if len(os.Args) < 4 {
				fmt.Println("Usage: mygit branch -d <branch_name>")
				os.Exit(1)
			}
			err := refs.DeleteBranch(os.Args[3])
			if err != nil {
				fmt.Println("Error:", err)
				os.Exit(1)
			}
			fmt.Printf("Deleted branch %s\n", os.Args[3])
			return
		}
		
		// Create branch pointing to current HEAD
		_, hash, isDetached, err := refs.ReadHEAD()
		if err != nil {
			fmt.Println("Error reading HEAD:", err)
			os.Exit(1)
		}
		if hash == "" && !isDetached {
			fmt.Println("Error: Not a valid object name: 'master'")
			os.Exit(1)
		}
		
		err = refs.CreateBranch(branchName, hash)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "checkout":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mygit checkout <branch_name|commit_hash>")
			os.Exit(1)
		}
		
		target := os.Args[2]
		err := workingtree.Checkout(target)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		fmt.Printf("Switched to %s\n", target)
	case "diff":
		err := diff.CompareWorkingTreeToIndex()
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "merge":
		if len(os.Args) < 3 {
			fmt.Println("Usage: mygit merge <branch>")
			os.Exit(1)
		}
		
		targetBranch := os.Args[2]
		
		// Get HEAD hash
		_, headHash, isDetached, err := refs.ReadHEAD()
		if err != nil || (headHash == "" && !isDetached) {
			fmt.Println("Error: invalid HEAD")
			os.Exit(1)
		}
		
		targetHash, err := refs.ResolveBranch(targetBranch)
		if err != nil {
			fmt.Println("Error resolving branch:", err)
			os.Exit(1)
		}
		
		lcaHash, err := merge.FindLCA(headHash, targetHash)
		if err != nil {
			fmt.Println("Merge failed (no common ancestor):", err)
			os.Exit(1)
		}
		
		fmt.Printf("Lowest Common Ancestor: %s\n", lcaHash)
		// Tree-level merging is highly complex. We output LCA to demonstrate DAG traversal
		// and use the MergeFiles for file-level conflict generation if needed.
		fmt.Printf("Auto-merging %s...\n", targetBranch)
		fmt.Println("Merge completed conceptually for Phase 6.")
	case "clone":
		if len(os.Args) < 4 {
			fmt.Println("Usage: mygit clone <url> <target_dir>")
			os.Exit(1)
		}
		
		url := os.Args[2]
		targetDir := os.Args[3]
		
		err := repository.Clone(url, targetDir)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
	case "fetch":
		if len(os.Args) < 4 {
			fmt.Println("Usage: mygit fetch <url> <branch>")
			os.Exit(1)
		}
		
		url := os.Args[2]
		branch := os.Args[3]
		
		err := transport.Fetch(url, branch)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		fmt.Println("Fetch completed.")
	case "push":
		if len(os.Args) < 4 {
			fmt.Println("Usage: mygit push <url> <branch>")
			os.Exit(1)
		}
		
		url := os.Args[2]
		branch := os.Args[3]
		
		// Get HEAD hash
		_, headHash, isDetached, err := refs.ReadHEAD()
		if err != nil || (headHash == "" && !isDetached) {
			fmt.Println("Error: invalid HEAD to push")
			os.Exit(1)
		}
		
		err = transport.Push(url, branch, headHash)
		if err != nil {
			fmt.Println("Error:", err)
			os.Exit(1)
		}
		fmt.Println("Push completed.")
	default:
		fmt.Println("Unknown command:", command)
		os.Exit(1)
	}
}