package main

import "fmt"

type Balanca struct{ Peso int }
type Caminhao struct{ Peso int }

type Pesagem struct {
	Balanca
	Caminhao
}

func main() {
	p := Pesagem{}
	fmt.Println(p.Peso)
}
