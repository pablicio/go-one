package main

import (
	"fmt"
	"maps"
	"slices"

	"leme/ticket"
)

func turnoPorPlaca(turno []ticket.Ticket) map[string][]int {
	r := map[string][]int{}
	for _, t := range turno {
		r[t.Placa] = append(r[t.Placa], t.Peso)
	}
	return r
}

func main() {
	turno := []ticket.Ticket{
		{Placa: "QHK4B21", Peso: 38240},
		{Placa: "RTA9C03", Peso: 41005},
		{Placa: "QHK4B21", Peso: 38250},
		{Placa: "MLP2D44", Peso: 512},
	}
	r := turnoPorPlaca(turno)
	for _, p := range slices.Sorted(maps.Keys(r)) {
		fmt.Println(p, r[p])
	}
}
