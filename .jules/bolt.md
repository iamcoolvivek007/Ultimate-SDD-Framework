## 2024-03-24 - [Optimizing File Walk in LSP]
**Learning:** `filepath.Walk` calls `lstat` for every file, which is slow for large codebases. `filepath.WalkDir` (Go 1.16+) avoids this by using directory entry type info.
**Action:** Use `filepath.WalkDir` for file traversals, especially when filtering by directory or file name before reading metadata.

## 2024-03-24 - [Optimizing Regex Compilation in LSP]
**Learning:** `regexp.MustCompile` inside hot loops/functions causes massive overhead (~30µs/op). Moving to package-level `var` reduces it to ~8µs/op (3.7x speedup) and drastically cuts allocations.
**Action:** Always define regex patterns as package-level variables or `sync.Once` singletons.
