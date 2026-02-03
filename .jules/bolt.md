## 2024-03-24 - [Optimizing File Walk in LSP]
**Learning:** `filepath.Walk` calls `lstat` for every file, which is slow for large codebases. `filepath.WalkDir` (Go 1.16+) avoids this by using directory entry type info.
**Action:** Use `filepath.WalkDir` for file traversals, especially when filtering by directory or file name before reading metadata.

## 2024-03-24 - [Regex Compilation in Hot Paths]
**Learning:** Compiling regexes inside frequently called functions (like parsers) kills performance.
**Action:** Move `regexp.MustCompile` to package-level variables. Achieved ~5x speedup in LSP indexer.
