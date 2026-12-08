package turno

import (
	"errors"
	"slices"
	"testing"
	"time"

	"leme/ticket"
)

func TestRegistra(t *testing.T) {
	quando := time.Date(2026, time.April, 9, 4, 52, 10, 0,
		time.UTC)
	qhk := ticket.Ticket{Placa: "QHK4B21", Estavel: quando,
		Peso: 38240, Falou: true}
	rta := ticket.Ticket{Placa: "RTA9C03",
		Estavel: quando.Add(time.Minute), Peso: 41005,
		Falou: true}

	casos := []struct {
		nome    string
		entrada []ticket.Ticket
		quantos int
		erro    error
		pesos   []int
	}{
		{"um ticket", []ticket.Ticket{qhk}, 1, nil,
			[]int{38240}},
		{"dois diferentes", []ticket.Ticket{qhk, rta}, 2, nil,
			[]int{38240, 41005}},
		{"o mesmo duas vezes", []ticket.Ticket{qhk, qhk}, 1,
			ErrDuplicado, []int{38240}},
		{"repetido no fim", []ticket.Ticket{qhk, rta, qhk}, 2,
			ErrDuplicado, []int{38240, 41005}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var tu Turno
			var err error
			for _, tk := range c.entrada {
				err = tu.Registra(tk)
			}
			if !errors.Is(err, c.erro) {
				t.Errorf("erro = %v, queria %v", err, c.erro)
			}
			if tu.Len() != c.quantos {
				t.Errorf("Len() = %d, queria %d",
					tu.Len(), c.quantos)
			}
			if !slices.Equal(tu.Pesos(), c.pesos) {
				t.Errorf("Pesos() = %v, queria %v",
					tu.Pesos(), c.pesos)
			}
		})
	}
}
