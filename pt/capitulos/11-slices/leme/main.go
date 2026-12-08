package main

import (
	"fmt"
	"slices"

	"leme/ticket"
)

func main() {
	pesos := [3]int{38240, 41005, 512}
	fmt.Println(pesos, len(pesos))

	var turno []ticket.Ticket
	fmt.Println(turno == nil, len(turno), turno)
	turno = append(turno,
		ticket.Ticket{Placa: "QHK4B21", Peso: 38240})
	turno = append(turno,
		ticket.Ticket{Placa: "RTA9C03", Peso: 41005},
		ticket.Ticket{Placa: "MLP2D44", Peso: 512})
	fmt.Println(len(turno), turno[0].Placa, turno[2].Peso)

	var c []int
	for i := 0; i < 9; i++ {
		c = append(c, i)
		fmt.Print(cap(c), " ")
	}
	fmt.Println()

	a := []int{38240, 41005, 512, 39880}
	b := a[:2]
	fmt.Println(b, len(b), cap(b))
	b[0] = 1
	fmt.Println(a)
	b = append(b, 99)
	fmt.Println(a)

	d := make([]int, 2)
	n := copy(d, a)
	fmt.Println(d, n)

	for _, t := range turno {
		t.Peso = 0
	}
	fmt.Println(turno[0].Peso)
	for i := range turno {
		turno[i].Peso += 1
	}
	fmt.Println(turno[0].Peso)

	placas := []string{"QHK4B21", "RTA9C03", "MLP2D44"}
	fmt.Println(slices.Contains(placas, "RTA9C03"), slices.Index(placas, "MLP2D44"))
	fmt.Println(placas[1:], placas[:1], placas[3:])
	m := make([]ticket.Ticket, 0, 300)
	fmt.Println(len(m), cap(m))
}
