package lsp

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkParseGoSymbols(b *testing.B) {
	content := `
package main

import "fmt"

func main() {
	fmt.Println("Hello")
}

func add(a, b int) int {
	return a + b
}

type User struct {
	Name string
}

type Service interface {
	Do()
}
`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parseGoSymbols(content, "main.go")
	}
}

func BenchmarkParseJSSymbols(b *testing.B) {
	content := `
import React from 'react';

function App() {
  return <div>Hello</div>;
}

class User {
  constructor(name) {
    this.name = name;
  }
}

export const helper = () => {};

export default class Main extends React.Component {
  render() {
    return null;
  }
}
`
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		parseJSSymbols(content, "app.js")
	}
}

func BenchmarkIndexer_Index(b *testing.B) {
	wd, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	// Use project root as test data
	root := filepath.Join(wd, "../..")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		indexer := NewIndexer(root)
		if err := indexer.Index(); err != nil {
			b.Fatal(err)
		}
	}
}
