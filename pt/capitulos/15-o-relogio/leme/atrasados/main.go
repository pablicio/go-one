package main

import (
	"fmt"
	"time"

	"leme/ticket"
)

func atrasados(
	turno []ticket.Ticket, enviados map[string]time.Time,
) []string {
	var r []string
	for _, t := range turno {
		env, ok := enviados[t.Placa]
		if !ok || t.Atrasou(env) {
			r = append(r, t.Placa)
		}
	}
	return r
}

func main() {
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	dia := func(h, m, s int) time.Time {
		return time.Date(2026, time.March, 13, h, m, s, 0, sp)
	}
	turno := []ticket.Ticket{
		{Placa: "KBC1A22", Estavel: dia(4, 31, 0)},
		{Placa: "QHK4B21", Estavel: dia(4, 52, 10)},
		{Placa: "RTA9C03", Estavel: dia(4, 52, 50)},
		{Placa: "MLP2D44", Estavel: dia(5, 17, 0)},
	}
	enviados := map[string]time.Time{
		"KBC1A22": dia(4, 31, 14),
		"QHK4B21": dia(4, 52, 26),
		"RTA9C03": dia(4, 53, 7),
	}
	r := atrasados(turno, enviados)
	fmt.Println(r, "multa: R$", len(r)*85)
	turno[1].Pesa(38240)
	fmt.Println(turno[1].Linha())
}
