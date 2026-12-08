package main

import (
	"fmt"

	"leme/ticket"
)

func main() {
	turno := []ticket.Ticket{
		{Placa: "KBC1A22", Hora: "04:31", Peso: 37100},
		{Placa: "RTX0B11", Hora: "", Peso: 0},
		{Placa: "QHK4B21", Hora: "04:52", Peso: 38240},
		{Placa: "RTA9C03", Hora: "05:17", Peso: 41005},
	}
	for i, t := range turno {
		if t.Hora == "" {
			fmt.Println(i, t.Placa, "sem hora: pula")
			continue
		}
		if t.Hora >= "04:50" {
			fmt.Println("primeiro das 4h50:", t.Placa, t.Hora)
			break
		}
		fmt.Println(i, t.Placa, "antes das 4h50")
	}
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()
	n := 3
	for n > 0 {
		n--
	}
	fmt.Println(n)
	estados := []ticket.Estado{ticket.Aguardando, ticket.Pesado,
		ticket.Enviado, ticket.Recusado}
	for _, e := range estados {
		switch e {
		case ticket.Aguardando:
			fmt.Println("não imprime")
		case ticket.Pesado, ticket.Enviado:
			fmt.Println("imprime:", e)
		default:
			fmt.Println("avisa a Célia:", e)
		}
	}
	for _, kg := range []int{0, 512, 38240, 61000} {
		switch {
		case kg == 0:
			fmt.Println(kg, "plataforma vazia")
		case kg < 1000:
			fmt.Println(kg, "carro pequeno")
		case kg <= 57000:
			fmt.Println(kg, "caminhão")
		default:
			fmt.Println(kg, "acima do limite da balança")
		}
	}
	tentativas := 0
	falou := false
	for !falou {
		tentativas++
		if tentativas == 5 {
			falou = true
		}
	}
	fmt.Println(tentativas)
	if x := len(turno); x > 3 {
		fmt.Println("turno cheio:", x)
	}
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()
	fmt.Println(ticket.Estado(7))
}
