package main

import (
	"strings"
	"testing"
	"time"

	"leme/ticket"
)

func TestLogDaManha(t *testing.T) {
	var b strings.Builder
	log := logDaManha(&b)
	tk := ticket.Ticket{Placa: "QHK4B21",
		Estavel: time.Date(2026, 4, 23, 4, 52, 10, 0, time.UTC)}
	tk.Pesa(38240)
	log.Info("pesado", "ticket", tk)
	queria := "level=INFO msg=pesado ticket.hora=04:52:10 " +
		"ticket.placa=QHK4B21 ticket.kg=38240 " +
		"ticket.estado=pesado\n"
	if b.String() != queria {
		t.Errorf("log:\n%s\nqueria:\n%s", b.String(), queria)
	}
}
