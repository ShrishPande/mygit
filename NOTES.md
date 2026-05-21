# Technical Notes: Git Concepts & Algorithms in Go

This document outlines the core computer science concepts, Git internal algorithms, and the specific Go standard library packages used to build `mygit`.

## 1. Immutable Object Storage (Loose Objects)
Git is fundamentally a content-addressable filesystem. Data is stored based on the cryptographic hash of its contents, making it immutable.

*   **Algorithm (SHA-1)**: Every object (blob, tree, commit) is prefixed with a header (`<type> <size>\0`) and then hashed using SHA-1. The resulting 40-character hex string becomes the file path (`.git/objects/xx/xxxx...`).
*   **Compression (Deflate/Zlib)**: To save space, the object (header + content) is compressed before writing to disk.
*   **Go Packages Used**:
    *   `crypto/sha1`: Used `sha1.Sum()` to compute the deterministic 20-byte hash.
    *   `encoding/hex`: Used `hex.EncodeToString()` to convert the 20-byte hash into the 40-character directory/file path.
    *   `compress/zlib`: Used `zlib.NewWriter()` and `zlib.NewReader()` to compress/decompress objects seamlessly.

## 2. The Index (Staging Area)
The index (`.git/index`) is a highly complex binary cache (DIRC format) that maps the working tree to the object database. It allows Git to quickly determine if a file has changed without re-hashing it.

*   **Structure**: 12-byte header (DIRC, version, entry count), followed by variable-length entries containing stat data (ctime, mtime, dev, ino, mode, uid, gid, size), the 20-byte SHA-1 hash, and the null-terminated file path. The entire file is padded with null bytes and ends with a 20-byte SHA-1 checksum.
*   **Go Packages Used**:
    *   `encoding/binary`: Used `binary.BigEndian.Uint32()` and `binary.Write()` to read and write exact byte layouts for C-style structs, as Git expects Big-Endian format.
    *   `os`: Used `os.Stat()` to populate the index metadata (`ModTime()`, `Size()`).

## 3. Directed Acyclic Graphs (DAG) & Graph Traversal
Git history is not a linear list; it is a Directed Acyclic Graph (DAG) where commits point to their parent(s).

*   **History (`log`)**: Traverse the graph backward from `HEAD` by recursively reading parent commit hashes.
*   **Lowest Common Ancestor (LCA)**: For 3-way merges, Git must find the most recent common ancestor between two branches.
    *   **Algorithm**: We implemented a **Breadth-First Search (BFS)** using a queue. We traverse backwards from both branch tips simultaneously, marking visited commits until an intersection is found.
*   **Go Concepts Used**: Standard slice-based queues (`queue := []string{hash}`) and maps (`visited := make(map[string]bool)`) for graph traversal in `internal/merge/merge.go`.

## 4. Myers Shortest Edit Script (Diffing)
To compare two files and generate a patch (Diff), Git uses the Myers algorithm.

*   **Algorithm**: It models the diff as finding the shortest path through an edit graph from `(0,0)` to `(N,M)`. Diagonal moves represent unchanged lines, horizontal moves represent deletions, and vertical moves represent insertions. 
*   **Go Concepts Used**: 2D slices/matrices in `internal/diff/diff.go` to calculate the mathematical distance (D) and paths across the edit graph.

## 5. Packfiles & Delta Compression
Loose objects are inefficient for storing thousands of minor revisions of the same file. Git packs them into `.pack` files and uses `.idx` files for O(1) lookups.

*   **Pack Index (`.idx` v2)**: Uses a 256-entry **Fan-out table** for rapid binary searching. It maps the first byte of a hash to an accumulated count, narrowing the search space.
*   **Delta Compression (`OBJ_OFS_DELTA`)**: Instead of storing the full file, Git stores a negative byte offset pointing to a "base object", followed by a sequence of highly compressed instructions (Copy or Insert).
*   **Algorithm (Variable-Length Integers)**: Git aggressively compresses headers using MSB (Most Significant Bit) encoding, where the 8th bit of a byte dictates if the integer continues into the next byte.
*   **Go Packages Used**:
    *   `os`: Used `file.Seek()` to jump to exact byte offsets dictated by the `.idx` file.
    *   `io`: Used `io.ReadFull()` and `bytes.Buffer` for precise byte-level manipulation of the delta instruction stream in `internal/pack/delta.go`.
    *   Bitwise operators: Heavy use of bitwise shifting (`<< 7`, `& 0x7F`, `& 0x80`) to parse MSB variable-length integers and Delta COPY commands.

## 6. Atomic Filesystem Operations
Git guarantees repository integrity even if the system crashes midway through writing an object.

*   **Algorithm**: Objects are never written directly to their final path. They are written to a temporary file (`tmp_obj_xxx`) in the same directory. Once fully written and flushed, the file is atomically renamed to its final hash name.
*   **Go Packages Used**:
    *   `os`: Used `os.CreateTemp()` and `os.Rename()`. On POSIX systems, `rename` is an atomic system call, guaranteeing the file either perfectly exists or doesn't.
