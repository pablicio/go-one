package main

import "fmt"

type Ticket struct {
	Placa string
	Peso  int
}

func main() {
	x := Ticket{Placa: "QHK4B21", Peso: 38240}
	fmt.Println(x.Pesso)
}
