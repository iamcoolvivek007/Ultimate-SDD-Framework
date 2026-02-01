package lsp

import (
	"testing"
)

func TestParseGoSymbols(t *testing.T) {
	content := `
package main

type User struct {
	Name string
}

func (u *User) GetName() string {
	return u.Name
}

func NewUser() *User {
	return &User{}
}
`
	symbols := parseGoSymbols(content, "test.go")

	expected := []Symbol{
		{
			Name: "User",
			Kind: "struct",
			File: "test.go",
			Line: 4,
		},
		{
			Name:      "GetName",
			Kind:      "method",
			File:      "test.go",
			Line:  8,
			Signature: "func (u *User) GetName() string",
			Parent:    "User",
		},
		{
			Name:      "NewUser",
			Kind:      "function",
			File:      "test.go",
			Line:  12,
			Signature: "func NewUser() *User",
		},
	}

	if len(symbols) != len(expected) {
		t.Fatalf("Expected %d symbols, got %d", len(expected), len(symbols))
	}

	for i, sym := range symbols {
		// Reset doc comment as we don't check it here and it might differ
		sym.DocComment = ""
		// We need to check fields manually or be careful with comparison
		if sym.Name != expected[i].Name {
			t.Errorf("Symbol %d: expected Name %s, got %s", i, expected[i].Name, sym.Name)
		}
		if sym.Kind != expected[i].Kind {
			t.Errorf("Symbol %d: expected Kind %s, got %s", i, expected[i].Kind, sym.Kind)
		}
		if sym.File != expected[i].File {
			t.Errorf("Symbol %d: expected File %s, got %s", i, expected[i].File, sym.File)
		}
		if sym.Line != expected[i].Line {
			t.Errorf("Symbol %d: expected Line %d, got %d", i, expected[i].Line, sym.Line)
		}
		if sym.Parent != expected[i].Parent {
			t.Errorf("Symbol %d: expected Parent %s, got %s", i, expected[i].Parent, sym.Parent)
		}
	}
}
