# MyGit Testing Guide

This guide provides step-by-step instructions to verify that `mygit` works exactly like the standard Git CLI and maintains 100% binary compatibility.

First, ensure you have compiled the binary:
```bash
go build -o mygit cmd/mygit/main.go
```

## 1. Core Object Database & Porcelain Commit

Verify that `mygit` can initialize a repository, ignore files, stage files, and create a commit.

```bash
# Setup
mkdir test_repo && cd test_repo
../mygit init

# Verify init structure
ls -la .git/
ls -la .git/objects/
ls -la .git/refs/

# Test ignore
echo "*.log" > .gitignore
echo "secret data" > ignored.log
echo "hello world" > hello.txt

# Add and Status
../mygit status
../mygit add .
../mygit status  # Should show hello.txt and .gitignore staged, and skip ignored.log

# Commit
../mygit commit -m "Initial commit"

# Verify with standard Git
git log  # Should perfectly read the commit you just made with mygit!
```

## 2. Branching & Checkout

Verify that the working tree can be restored and references updated.

```bash
# Create a new branch
../mygit branch feature-1
../mygit checkout feature-1

# Make a modification
echo "feature data" > feature.txt
../mygit add .
../mygit commit -m "Feature commit"

# Switch back and forth
ls -la  # feature.txt exists
../mygit checkout main
ls -la  # feature.txt is gone, working tree restored to main
```

## 3. Diff & Merge Algorithms

Verify Myers diff and LCA graph traversal.

```bash
# Diff
echo "modified hello" > hello.txt
../mygit diff  # Should show short edit script diff

# Merge (Concept verification)
../mygit checkout main
../mygit branch feature-2
../mygit checkout feature-2
echo "feature 2" > feature2.txt
../mygit add .
../mygit commit -m "Feature 2"

../mygit checkout main
echo "main modification" > main.txt
../mygit add .
../mygit commit -m "Main commit"

../mygit merge feature-2 # Should identify the correct Lowest Common Ancestor commit hash
```

## 4. Packfiles & Delta Compression

Verify that `mygit` can dynamically unpack and decode highly compressed Git Packfiles.

```bash
# Force standard Git to pack all loose objects and delete them
git gc --prune=now

# Verify loose objects are gone
ls -la .git/objects/  # You should only see 'info' and 'pack' directories

# Get the HEAD commit hash
HASH=$(git rev-parse HEAD)

# Let mygit read the commit from the packfile
../mygit cat-file -p $HASH

# You can also get a Tree or Blob hash and read it:
TREE_HASH=$(git ls-tree HEAD | head -n 1 | awk '{print $3}')
../mygit cat-file -p $TREE_HASH
```

## 5. Distributed Synchronization

Verify the local transport architecture (fetching and pushing objects).

```bash
cd ..
# Clone the repository
./mygit clone test_repo cloned_repo
cd cloned_repo

# Verify it was cloned correctly
cat hello.txt
git log

# Push a new commit back to the original repo
echo "cloned data" > clone.txt
../mygit add .
../mygit commit -m "Commit from cloned repo"
../mygit push ../test_repo main

# Verify the remote repo received it
cd ../test_repo
git log main  # You should see "Commit from cloned repo"
```
