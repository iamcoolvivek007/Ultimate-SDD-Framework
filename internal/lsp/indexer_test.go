package lsp

import (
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
