package main

import "fmt"

type Ticket struct {
	Peso int
}

func (t Ticket) Corrige(kg int) {
	t.Peso = kg
}

func main() {
	t := Ticket{Peso: 38240}
	t.Corrige(38360)
	fmt.Println(t.Peso)
}
