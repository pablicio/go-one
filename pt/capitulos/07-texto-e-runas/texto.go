package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

func main() {
	cidade := "São Francisco"
	fmt.Println(len("Irene"), len(cidade))
	fmt.Println(utf8.RuneCountInString(cidade))
	fmt.Println(cidade[1], string(cidade[1]))
	fmt.Printf("%q\n", cidade[:2])
	for i, r := range "São" {
		fmt.Println(i, r, string(r))
	}

	placa := "  qhk4b21 "
	fmt.Printf("%q\n", strings.ToUpper(strings.TrimSpace(placa)))
	fmt.Println(strings.EqualFold("qhk4b21", "QHK4B21"))
	fmt.Println(strings.Split("QHK4B21;38240", ";"))
	fmt.Println(strings.Fields("  QHK4B21   38240 "))
	fmt.Println(strings.Contains(cidade, "Fran"))
	fmt.Println(strings.HasPrefix("QHK4B21", "QHK"))
	fmt.Println(strings.Join([]string{"QHK4B21", "38240"}, " | "))
	fmt.Println(strings.Repeat("-", 10))

	n, err := strconv.Atoi("38240")
	fmt.Println(n, err)
	n, err = strconv.Atoi("38.240")
	fmt.Println(n, err)
	n, err = strconv.Atoi(" 38240")
	fmt.Println(n, err)
	fmt.Println("38240"+"1", 38240+1)
}
