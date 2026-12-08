package papel

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"leme/ticket"
)

func turnoDeTeste() []ticket.Ticket {
	dia := func(h, m int) time.Time {
		return time.Date(2026, time.April, 10, h, m, 0, 0,
			time.UTC)
	}
	return []ticket.Ticket{
		{Placa: "QHK4B21", Estavel: dia(4, 52), Peso: 38240},
		{Placa: "RTA9C03", Estavel: dia(5, 17), Peso: 41005},
	}
}

func TestEscreve(t *testing.T) {
	var b strings.Builder
	err := Escreve(&b, "10/04/2026", turnoDeTeste())
	if err != nil {
		t.Fatal(err)
	}
	queria := "TERMINAL GRÃOS SÃO FRANCISCO\n" +
		"Turno de 10/04/2026\n\n" +
		"04:52  QHK4B21    38240 kg\n" +
		"05:17  RTA9C03    41005 kg\n\n" +
		"2 tickets, 79245 kg\n"
	if b.String() != queria {
		t.Errorf("papel diferente:\n%s\nqueria:\n%s",
			b.String(), queria)
	}
}

func TestMesmoInteiro(t *testing.T) {
	tickets := turnoDeTeste()
	var b strings.Builder
	Escreve(&b, "10/04/2026", tickets)
	linhas := strings.Split(b.String(), "\n")[3:5]
	for i, l := range linhas {
		campos := strings.Fields(l)
		kg, err := strconv.Atoi(campos[2])
		if err != nil || kg != tickets[i].Peso {
			t.Errorf("linha %q: peso %q, struct %d",
				l, campos[2], tickets[i].Peso)
		}
	}
}

func TestTotalSingularEZero(t *testing.T) {
	var um, zero strings.Builder
	Escreve(&um, "x", turnoDeTeste()[:1])
	Escreve(&zero, "x", nil)
	if !strings.HasSuffix(um.String(), "\n1 ticket, 38240 kg\n") {
		t.Errorf("um:\n%s", um.String())
	}
	if !strings.HasSuffix(zero.String(), "\n0 tickets, 0 kg\n") {
		t.Errorf("zero:\n%s", zero.String())
	}
}
