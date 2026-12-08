package turno

import (
	"errors"
	"slices"
	"testing"
	"time"

	"leme/ticket"
)

func em(h, m, s int) time.Time {
	return time.Date(2026, 4, 29, h, m, s, 0, time.UTC)
}

func tk(placa string, quando time.Time, kg int) ticket.Ticket {
	return ticket.Ticket{Placa: placa, Estavel: quando,
		Peso: kg, Falou: true}
}

func TestRegistra(t *testing.T) {
	qhk := tk("QHK4B21", em(4, 52, 10), 38240)
	rta := tk("RTA9C03", em(4, 53, 10), 41005)
	casos := []struct {
		nome    string
		entrada []ticket.Ticket
		erro    error
		pesos   []int
	}{
		{"um ticket", []ticket.Ticket{qhk}, nil,
			[]int{38240}},
		{"dois diferentes", []ticket.Ticket{qhk, rta}, nil,
			[]int{38240, 41005}},
		{"o mesmo duas vezes", []ticket.Ticket{qhk, qhk},
			ErrDuplicado, []int{38240}},
		{"recuou e pesou de novo", []ticket.Ticket{qhk,
			tk("QHK4B21", em(4, 52, 41), 38250)},
			ErrDuplicado, []int{38240}},
		{"na virada do minuto", []ticket.Ticket{
			tk("QHK4B21", em(4, 52, 59), 38240),
			tk("QHK4B21", em(4, 53, 5), 38250)},
			ErrDuplicado, []int{38240}},
		{"segunda viagem", []ticket.Ticket{qhk,
			tk("QHK4B21", em(6, 40, 0), 37980)},
			nil, []int{38240, 37980}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var tu Turno
			var err error
			for _, x := range c.entrada {
				err = tu.Registra(x)
			}
			if !errors.Is(err, c.erro) {
				t.Errorf("erro = %v, queria %v", err, c.erro)
			}
			if !slices.Equal(tu.Pesos(), c.pesos) {
				t.Errorf("Pesos() = %v, queria %v",
					tu.Pesos(), c.pesos)
			}
		})
	}
}
