package main

import (
	"errors"
	"fmt"

	"leme/ticket"
)

type Recusa struct{ Codigo int }

func (r *Recusa) Error() string {
	return fmt.Sprintf("recusa %d", r.Codigo)
}

func posta(falha bool) error {
	var r *Recusa
	if falha {
		r = &Recusa{Codigo: 422}
	}
	return r
}

func main() {
	t := ticket.Ticket{Placa: "QHK4B21"}
	fmt.Println(pesa(balancaDeMentira{kg: 38240}, &t), t.Linha())

	u := ticket.Ticket{Placa: "RTA9C03"}
	err := pesa(balancaDeMentira{err: errors.New("cabo solto")}, &u)
	fmt.Println(err, u.Estado)

	irene := &balancaDaIrene{leituras: []int{41005}}
	fmt.Println(pesa(irene, &u), u.Peso)
	fmt.Println(pesa(irene, &u))

	var b Balanca
	fmt.Println(b == nil)
	b = balancaDeMentira{kg: 512}
	fmt.Printf("%T %v\n", b, b)
	m, ok := b.(balancaDeMentira)
	fmt.Println(m.kg, ok)
	_, ok = b.(*balancaDaIrene)
	fmt.Println(ok)
	for _, x := range []Balanca{b, irene} {
		switch v := x.(type) {
		case balancaDeMentira:
			fmt.Println("de mentira:", v.kg)
		case *balancaDaIrene:
			fmt.Println("da Irene:", len(v.leituras), "leituras")
		}
	}

	err = posta(false)
	fmt.Println(err == nil, err)

	var qualquer any = 38240
	fmt.Printf("%T\n", qualquer)
	var s fmt.Stringer = ticket.Pesado
	fmt.Println(s.String())
	var e error = &Recusa{Codigo: 422}
	fmt.Println(e.Error())

	r := &balancaRepetida{kg: 38240}
	for i := 0; i < 3; i++ {
		t := ticket.Ticket{Placa: "QHK4B21"}
		pesa(r, &t)
	}
	fmt.Println(r.lidas)

	x := ticket.Ticket{Placa: "QHK4B21"}
	fmt.Println(pesaComTentativas(&balancaInstavel{falhas: 2,
		kg: 38240}, &x, 2), x.Estado)
	y := ticket.Ticket{Placa: "QHK4B21"}
	fmt.Println(pesaComTentativas(&balancaInstavel{falhas: 2,
		kg: 38240}, &y, 3), y.Estado)
}
