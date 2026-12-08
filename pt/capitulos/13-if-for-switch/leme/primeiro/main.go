package main

import (
	"fmt"

	"leme/ticket"
)

func primeiroDepois(
	turno []ticket.Ticket, hora string,
) (ticket.Ticket, bool) {
	for _, t := range turno {
		if len(t.Hora) != 5 || t.Hora[2] != ':' {
			continue
		}
		if t.Hora >= hora {
			return t, true
		}
	}
	return ticket.Ticket{}, false
}

func main() {
	turno := []ticket.Ticket{
		{Placa: "KBC1A22", Hora: "04:31"},
		{Placa: "MNP7C88", Hora: "4:31"},
		{Placa: "RTX0B11", Hora: ""},
		{Placa: "QHK4B21", Hora: "04:52"},
	}
	t, ok := primeiroDepois(turno, "04:50")
	fmt.Println(t.Placa, t.Hora, ok)
	t, ok = primeiroDepois(turno, "06:00")
	fmt.Printf("%q %v\n", t.Placa, ok)
}
