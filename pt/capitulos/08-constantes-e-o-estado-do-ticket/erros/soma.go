package main

import "fmt"

type Quilos int
type Reais int

func main() {
	peso := Quilos(38240)
	valor := Reais(85)
	fmt.Println(peso + valor)
}
