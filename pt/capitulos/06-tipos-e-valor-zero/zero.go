package main

import "fmt"

func main() {
	var peso int
	var placa string
	var estavel bool
	fmt.Println(peso, placa, estavel)
	fmt.Printf("%d %q %t\n", peso, placa, estavel)
	fmt.Printf("%T %T %T\n", peso, placa, estavel)
}
