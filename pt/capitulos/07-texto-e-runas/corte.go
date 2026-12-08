package main

import (
	"fmt"
	"unicode/utf8"
)

func cortaBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func cortaRunas(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func main() {
	nome := "Conceição"
	fmt.Println(len(nome), utf8.RuneCountInString(nome))
	fmt.Printf("%q\n", cortaBytes(nome, 9))
	fmt.Println(utf8.ValidString(cortaBytes(nome, 9)))
	fmt.Printf("%q\n", cortaRunas(nome, 8))
	fmt.Printf("[%-12s]\n", "Conceição")
	fmt.Printf("[%-12s]\n", "Conceicao")
}
