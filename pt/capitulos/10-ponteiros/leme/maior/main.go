package main

import (
	"fmt"

	"leme/ticket"
)

func maisPesado(a, b *ticket.Ticket) *ticket.Ticket {
	if a == nil || b == nil {
		return nil
	}
	if a.Peso >= b.Peso {
		return a
	}
	return b
}

func main() {
	a := ticket.Novo("QHK4B21", "04:52")
	a.Pesa(38240)
	b := ticket.Novo("RTA9C03", "05:17")
	b.Pesa(41005)
	fmt.Println(maisPesado(a, b).Linha())
	fmt.Println(maisPesado(a, nil) == nil)
	maisPesado(a, b).Pesa(41100)
	fmt.Println(b.Linha())
}
