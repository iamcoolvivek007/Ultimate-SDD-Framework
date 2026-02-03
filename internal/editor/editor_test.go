package editor

import (
	"testing"
)

func TestParseCodeBlocks(t *testing.T) {
	e := &Editor{}
	response := `
Here is some go code:
` + "```go:main.go" + `
package main
import "fmt"
func main() {
	fmt.Println("Hello")
}
` + "```" + `

And some python:
` + "```python:script.py" + `
print("Hello")
` + "```" + `
`
	expected := []CodeBlock{
		{
			Language: "go",
			Filename: "main.go",
			Content: `package main
import "fmt"
func main() {
	fmt.Println("Hello")
}
`,
		},
		{
			Language: "python",
			Filename: "script.py",
			Content: `print("Hello")
`,
		},
	}

	blocks := e.ParseCodeBlocks(response)

	if len(blocks) != len(expected) {
		t.Fatalf("Expected %d blocks, got %d", len(expected), len(blocks))
	}

	for i, block := range blocks {
		if block.Language != expected[i].Language {
			t.Errorf("Block %d: expected language %s, got %s", i, expected[i].Language, block.Language)
		}
		if block.Filename != expected[i].Filename {
			t.Errorf("Block %d: expected filename %s, got %s", i, expected[i].Filename, block.Filename)
		}
		if block.Content != expected[i].Content {
			t.Errorf("Block %d: content mismatch.\nExpected:\n%q\nGot:\n%q", i, expected[i].Content, block.Content)
		}
	}
}

func BenchmarkParseCodeBlocks(b *testing.B) {
	e := &Editor{}
	response := `
Here is some go code:
` + "```go:main.go" + `
package main
import "fmt"
func main() {
	fmt.Println("Hello")
}
` + "```" + `

And some python:
` + "```python:script.py" + `
print("Hello")
` + "```" + `
`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.ParseCodeBlocks(response)
	}
}
