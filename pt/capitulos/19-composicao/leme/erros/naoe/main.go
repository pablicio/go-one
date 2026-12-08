package main

import (
	"fmt"

	"leme/ticket"
)

type Pesagem struct {
	ticket.Ticket
	Operador string
}

func imprime(t ticket.Ticket) { fmt.Println(t.Linha()) }

func main() {
	p := Pesagem{Operador: "Irene"}
	imprime(p)
}
