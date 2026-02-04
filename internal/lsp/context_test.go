package lsp

import (
	"strings"
	"testing"
)

func BenchmarkAnalyzeContext(b *testing.B) {
	// Create a large-ish context
	cc := &CodebaseContext{
		Files: make([]FileInfo, 100),
	}

	// Create dummy content that triggers various detections
	dummyContent := `
		package main
		import "github.com/gin-gonic/gin"
		import "database/sql"

		func main() {
			r := gin.Default()
			// some react code to trigger frontend detection
			// import React from 'react';
		}
	`
	// Repeat content to make it substantial (~5KB per file)
	fullContent := strings.Repeat(dummyContent, 20)

	for i := 0; i < 100; i++ {
		cc.Files[i] = FileInfo{
			Path:     "main.go",
			Type:     FileTypeGo,
			Content:  fullContent,
			Language: "Go",
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate the analysis workflow
		cc.analyzeStructure()
	}
}

func TestAnalyzeStructurePopulatesTechStack(t *testing.T) {
	// This test ensures our refactoring works correctly
	cc := &CodebaseContext{
		Files: []FileInfo{
			{
				Path:     "main.go",
				Type:     FileTypeGo,
				Content:  `import "github.com/gin-gonic/gin"`,
				Language: "Go",
			},
		},
	}

	cc.analyzeStructure()

	// Check if TechStack is populated in Structure
	stack := cc.Structure.TechStack

	foundGin := false
	for _, framework := range stack["Frameworks"] {
		if framework == "gin" {
			foundGin = true
			break
		}
	}

	if !foundGin {
		t.Errorf("Expected to find 'gin' in tech stack, but got: %v", stack)
	}
}
