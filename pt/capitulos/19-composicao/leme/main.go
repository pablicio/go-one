package main

import (
	"fmt"

	"leme/ticket"
)

type Pesagem struct {
	ticket.Ticket
	Operador string
	Via      int
}

func (p Pesagem) Linha() string {
	return fmt.Sprintf("%s | %s | %dª via",
		p.Ticket.Linha(), p.Operador, p.Via)
}

type balancaComLog struct {
	Balanca
	lidas []int
}

func (b *balancaComLog) Le() (int, error) {
	kg, err := b.Balanca.Le()
	if err == nil {
		b.lidas = append(b.lidas, kg)
	}
	fmt.Println("log da balança:", kg, err)
	return kg, err
}

type BalancaComTara interface {
	Balanca
	Tara() int
}

type daCasa struct{ balancaDeMentira }

func (daCasa) Tara() int { return 14200 }

func liquido(b BalancaComTara) (int, error) {
	kg, err := b.Le()
	if err != nil {
		return 0, err
	}
	return kg - b.Tara(), nil
}

func main() {
	p := Pesagem{
		Ticket:   ticket.Ticket{Placa: "QHK4B21"},
		Operador: "Irene",
		Via:      1,
	}
	p.Pesa(38240)
	fmt.Println(p.Placa, p.Peso, p.Estado)
	fmt.Println(p.Linha())
	fmt.Println(p.Ticket.Linha())
	fmt.Printf("%+v\n", p)

	b := &balancaComLog{Balanca: balancaDeMentira{kg: 41005}}
	t := ticket.Ticket{Placa: "RTA9C03"}
	fmt.Println(pesa(b, &t), b.lidas)

	fmt.Println(liquido(daCasa{balancaDeMentira{kg: 38240}}))

	c := &balancaContada{
		Balanca: &balancaInstavel{falhas: 2, kg: 38240},
	}
	x := ticket.Ticket{Placa: "QHK4B21"}
	fmt.Println(pesaComTentativas(c, &x, 3), c.erros)

	itens := []Linhador{
		ticket.Ticket{Placa: "RTA9C03", Peso: 41005},
		p,
	}
	for _, x := range itens {
		fmt.Println(x.Linha())
	}
}

type balancaContada struct {
	Balanca
	erros int
}

func (b *balancaContada) Le() (int, error) {
	kg, err := b.Balanca.Le()
	if err != nil {
		b.erros++
	}
	return kg, err
}

type Linhador interface {
	Linha() string
}
