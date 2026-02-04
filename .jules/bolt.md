## 2024-03-24 - [Optimizing File Walk in LSP]
**Learning:** `filepath.Walk` calls `lstat` for every file, which is slow for large codebases. `filepath.WalkDir` (Go 1.16+) avoids this by using directory entry type info.
**Action:** Use `filepath.WalkDir` for file traversals, especially when filtering by directory or file name before reading metadata.

## 2024-03-24 - [Regex Compilation in Hot Paths]
**Learning:** Compiling regexes inside frequently called functions (like parsers) kills performance.
**Action:** Move `regexp.MustCompile` to package-level variables. Achieved ~5x speedup in LSP indexer.

## 2026-02-04 - [Context Analysis Redundancy]
**Learning:** `strings.ToLower(file.Content)` is expensive (allocations). Calling it multiple times per file in separate analysis passes (structure vs tech stack) doubles memory usage.
**Action:** Merge analysis loops. Computed properties should be cached or computed in a single pass. Reduced memory by ~50% and time by ~26% in context analysis.
