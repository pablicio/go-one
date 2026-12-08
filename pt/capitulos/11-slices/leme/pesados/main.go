package main

import (
	"fmt"

	"leme/ticket"
)

func pesados(
	turno []ticket.Ticket, minimo int,
) []ticket.Ticket {
	var r []ticket.Ticket
	for _, t := range turno {
		if t.Peso >= minimo {
			r = append(r, t)
		}
	}
	return r
}

func main() {
	turno := []ticket.Ticket{
		{Placa: "QHK4B21", Peso: 38240},
		{Placa: "RTA9C03", Peso: 41005},
		{Placa: "MLP2D44", Peso: 512},
	}
	r := pesados(turno, 1000)
	for _, t := range r {
		fmt.Println(t.Placa, t.Peso)
	}
	r[0].Peso = 0
	fmt.Println(turno[0].Peso)

	manha := turno[:2:2]
	manha = append(manha, ticket.Ticket{Placa: "TARDE"})
	fmt.Println(turno[2].Placa, len(manha), cap(manha) >= 3)
}
