package main

import (
	"fmt"
	"time"

	"leme/ticket"
	"leme/turno"
)

func main() {
	em := func(h, m, s int) time.Time {
		return time.Date(2026, 4, 29, h, m, s, 0, time.UTC)
	}
	var tu turno.Turno
	for _, p := range []struct {
		quando time.Time
		kg     int
	}{
		{em(4, 52, 10), 38240},
		{em(4, 52, 41), 38250},
		{em(6, 40, 0), 37980},
	} {
		t := ticket.Ticket{Placa: "QHK4B21", Estavel: p.quando}
		t.Pesa(p.kg)
		fmt.Println(t.Linha(), "->", tu.Registra(t))
	}
	fmt.Println(tu.Pesos())
}
