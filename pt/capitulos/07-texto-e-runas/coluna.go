package main

import (
	"fmt"
	"strings"
)

func coluna(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s + strings.Repeat(" ", n-len(r))
}

func main() {
	fmt.Println("[" + coluna("Conceição", 8) + "]")
	fmt.Println("[" + coluna("Ivo", 8) + "]")
	fmt.Println("[" + coluna("São Francisco", 13) + "]")
}
