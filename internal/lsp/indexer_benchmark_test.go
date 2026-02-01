package lsp

import (
	"testing"
)

var benchmarkGoContent = `
package main

import (
	"fmt"
	"net/http"
)

type User struct {
	ID   int
	Name string
}

type Service interface {
	GetUser(id int) (*User, error)
}

func main() {
	fmt.Println("Hello, World!")
}

func (u *User) String() string {
	return u.Name
}

func NewUser(name string) *User {
	return &User{Name: name}
}
`

func BenchmarkParseGoSymbols(b *testing.B) {
	for i := 0; i < b.N; i++ {
		parseGoSymbols(benchmarkGoContent, "main.go")
	}
}
