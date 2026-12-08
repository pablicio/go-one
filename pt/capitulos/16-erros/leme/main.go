package main

import (
	"errors"
	"fmt"

	"leme/ticket"
)

func envia(t ticket.Ticket) error {
	if t.Peso <= 0 {
		return errors.New("bandeira recusou: peso inválido")
	}
	if t.Placa == "" {
		return fmt.Errorf(
			"bandeira recusou: ticket de %d kg sem placa", t.Peso)
	}
	return nil
}

func main() {
	t := ticket.Ticket{Placa: "QHK4B21", Peso: 0, Falou: true}
	envia(t)
	t.Estado = ticket.Enviado
	fmt.Println("ignorado:", t.Estado)

	t.Estado = ticket.Pesado
	err := envia(t)
	if err != nil {
		fmt.Println("erro:", err)
		t.Estado = ticket.Recusado
	} else {
		t.Estado = ticket.Enviado
	}
	fmt.Println("conferido:", t.Estado)

	fmt.Println(envia(ticket.Ticket{Peso: 512}))
	fmt.Println(envia(ticket.Ticket{Placa: "RTA9C03", Peso: 41005}))

	linhas := []string{"QHK4B21 38240", "RTA9C03 41005"}
	fmt.Println(salvaTurno("turno.txt", linhas))
	fmt.Println(salvaTurno("nao/existe/turno.txt", linhas))

	n, _ := fmt.Println("três")
	fmt.Println(n)

	turno := []ticket.Ticket{
		{Placa: "QHK4B21", Peso: 38240, Falou: true},
		{Peso: 512, Falou: true},
		{Placa: "RTA9C03"},
		{Placa: "PLT0000", Peso: 0, Falou: true},
		{Placa: "MLP2D44", Peso: -5, Falou: true},
	}
	for _, t := range turno {
		if err := t.Valida(); err != nil {
			fmt.Println("não envia:", err)
		}
	}
}
