package main

import (
	"fmt"
	"strings"
)

func main() {
	path := "github.com/mattn/go127-cutlast-example"
	dir, base, found := strings.CutLast(path, "/")
	fmt.Printf("CutLast: dir=%q base=%q found=%v\n", dir, base, found)
	// => CutLast: dir="github.com/mattn" base="go127-cutlast-example" found=true

	head, rest, _ := strings.Cut(path, "/")
	fmt.Printf("Cut:     head=%q rest=%q\n", head, rest)
	// => Cut:     head="github.com" rest="mattn/go127-cutlast-example"
}
