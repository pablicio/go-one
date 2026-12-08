package main

import (
	"fmt"

	"leme/t"
)

func main() {
	x := t.Ticket{Placa: "QHK4B21", peso: 38240}
	x.peso = 38240
	fmt.Println(x.peso)
}
