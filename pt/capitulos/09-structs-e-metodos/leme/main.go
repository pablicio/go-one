package main

import (
	"fmt"

	"leme/ticket"
)

func main() {
	var vazio ticket.Ticket
	fmt.Printf("%v\n", vazio)
	fmt.Printf("%+v\n", vazio)

	t := ticket.Ticket{
		Placa:  "QHK4B21",
		Hora:   "04:52",
		Peso:   38240,
		Falou:  true,
		Estado: ticket.Pesado,
	}
	fmt.Printf("%+v\n", t)
	fmt.Println(t.Placa, t.Peso)
	fmt.Println(t.Linha())
	fmt.Println(t.Estado)
	fmt.Printf("%d %v %s\n", t.Estado, t.Estado, t.Estado)

	outro := t
	outro.Peso = 38360
	fmt.Println(t.Peso, outro.Peso, t == outro)
	outro.Peso = 38240
	fmt.Println(t == outro)

	parcial := ticket.Ticket{Placa: "RTA9C03"}
	fmt.Println(parcial.Linha())

	fmt.Println(t.Pronto(), parcial.Pronto())
	fmt.Println(ticket.Ticket{Falou: true}.Pronto())
}
