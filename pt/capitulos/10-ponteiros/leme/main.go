package main

import (
	"fmt"

	"leme/ticket"
)

func corrigeCopia(t ticket.Ticket, kg int) {
	t.Peso = kg
	fmt.Println("dentro:", t.Peso)
}

func corrige(t *ticket.Ticket, kg int) {
	t.Peso = kg
}

func main() {
	t := ticket.Ticket{Placa: "QHK4B21", Hora: "04:52",
		Peso: 38240, Falou: true, Estado: ticket.Pesado}
	corrigeCopia(t, 38360)
	fmt.Println("fora:", t.Peso)

	corrige(&t, 38360)
	fmt.Println("fora:", t.Peso)

	p := &t
	fmt.Printf("%T %T\n", t, p)
	fmt.Println(p.Peso, (*p).Peso)
	p.Peso = 38240
	fmt.Println(t.Peso)

	n := ticket.Novo("RTA9C03", "05:17")
	fmt.Println(n.Linha())
	n.Pesa(41005)
	fmt.Println(n.Linha())
	fmt.Println(n)

	u := ticket.Ticket{Placa: "MLP2D44"}
	u.Pesa(512)
	fmt.Println(u.Linha())

	x := 38240
	px := &x
	*px = 38360
	fmt.Println(x, *px)

	q := new(ticket.Ticket)
	fmt.Printf("%+v\n", *q)

}
