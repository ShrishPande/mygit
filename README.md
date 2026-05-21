# MyGit: A Distributed Version Control System in Go

MyGit is a production-grade, distributed version control system built from scratch in Go. It is architecturally sound and strictly binary-compatible with Git's core internal structures. 

It successfully implements everything from the low-level object database and Packfile decompression, up to high-level Porcelain commands like `mygit commit` and `mygit clone`.

## Features

### 1. Object Database & Storage Engine
*   **Loose Objects**: Unified zlib-compressed, SHA-1 hashed storage engine (`.git/objects/xx/xxxx...`).
*   **Packfiles & Deltas**: Natively parses Git `.pack` and `.idx` files. It can decode variable-length headers, fan-out tables, and reconstruct objects dynamically using the `OBJ_OFS_DELTA` instruction algorithm.

### 2. Plumbing Commands (Low-Level)
*   `hash-object`: Hashes and writes blob objects.
*   `cat-file`: Inspects objects (supports `-p` for pretty-print). Dynamically falls back to packfiles if loose objects are packed.
*   `write-tree`: Recursively traverses directories to build and store Tree objects, respecting `.gitignore`.
*   `ls-tree`: Lists the contents of a tree object.
*   `commit-tree`: Creates Commit objects mapping to a specific tree and parent(s).

### 3. Staging Area (Index) & Working Tree
*   **Binary Index**: Parses and writes the highly complex `.git/index` (DIRC) binary format.
*   `.gitignore` **Support**: Evaluates glob patterns and directory scoping to exclude files from tracking.
*   `add`: Hashes files and meticulously writes the index format.
*   `status`: Compares the working tree against the index to detect modified and untracked files.

### 4. Branching, History & Porcelain (High-Level)
*   `commit`: High-level porcelain command. Reads the index, writes the tree, looks up `HEAD`, creates the commit, and updates the branch reference automatically.
*   `log`: Traverses the commit DAG backward to display history.
*   `branch`: Creates, lists, and deletes symbolic branch references (`.git/refs/heads/`).
*   `checkout`: Safely restores the working directory to match a commit's tree and updates the `HEAD` reference.

### 5. Diff & Merge Algorithms
*   `diff`: Implements the **Myers Shortest Edit Script** algorithm for creating patch-like outputs.
*   `merge`: Graph traversal using **Breadth-First Search (BFS)** to find the Lowest Common Ancestor (LCA) for 3-way merges.

### 6. Distributed Transport
*   Extensible `Transport` architecture.
*   `clone`: Initializes a local repository, fetches objects, and checks out the working tree.
*   `fetch`: Recursively downloads missing objects (commits, trees, blobs) from a remote.
*   `push`: Recursively uploads local objects and safely updates remote branch references.

## Architecture

The project is structured into clear domain packages:

```text
internal/
├── commit/      # Commit logic, DAG traversal (log), Porcelain 'commit'
├── diff/        # Myers diff algorithm implementation
├── ignore/      # .gitignore glob parsing and matching
├── index/       # Complex binary format parsing/writing for .git/index
├── merge/       # Lowest Common Ancestor (LCA) logic
├── objects/     # Binary format definitions for blobs, trees, commits
├── pack/        # .pack and .idx binary parsing, Delta compression algorithms
├── refs/        # Branch references and HEAD pointer management
├── repository/  # Repository lifecycle (init, clone)
├── storage/     # Unified object I/O engine (Loose Objects + Packfile fallback)
├── transport/   # Extensible interfaces for push/fetch sync protocols
├── tree/        # Recursive directory traversal engine
└── workingtree/ # Tree checkout and status comparisons
```

## Usage

Build the binary:

```bash
go build -o mygit cmd/mygit/main.go
```

Available commands:

```bash
./mygit init
./mygit add <file|dir>
./mygit status
./mygit commit -m "Message"

# Plumbing
./mygit hash-object -w <file>
./mygit cat-file -p <hash>
./mygit write-tree
./mygit commit-tree <tree_hash> -m "Message"

# Branching & History
./mygit log <commit_hash>
./mygit branch [name]
./mygit checkout <branch|hash>

# Diff & Merge
./mygit diff
./mygit merge <branch>

# Distributed
./mygit clone <url> <target_dir>
./mygit push <url> <branch>
./mygit fetch <url> <branch>
```

## Compatibility

`mygit` produces objects and structures that are 100% readable by the standard `git` CLI.
You can safely run commands like `git cat-file -p <hash>`, `git gc`, `git ls-files --stage`, and `git log` inside a repository created and managed entirely by `mygit`.
