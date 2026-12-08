package main

import (
	"fmt"

	"leme/ticket"
)

var porPlaca = map[string]ticket.Ticket{
	"QHK4B21": {Placa: "QHK4B21", Peso: 38240, Falou: true},
	"PLT0000": {Placa: "PLT0000", Peso: 0, Falou: true},
}

func pesoDa(placa string) (int, bool) {
	t, ok := porPlaca[placa]
	return t.Peso, ok
}

func main() {
	for _, p := range []string{"QHK4B21", "PLT0000", "ZZZ0000"} {
		if kg, ok := pesoDa(p); ok {
			fmt.Println(p, kg, "kg")
		} else {
			fmt.Println(p, "placa não encontrada")
		}
	}
}
