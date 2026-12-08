// Package turno guarda os tickets pesados num turno.
package turno

import (
	"errors"
	"fmt"
	"time"

	"leme/ticket"
)

// ErrDuplicado é o registro de um ticket que o turno já tem.
var ErrDuplicado = errors.New("ticket já registrado")

// Turno é a lista dos tickets de um turno, sem repetição.
type Turno struct {
	tickets []ticket.Ticket
	vistos  map[string]bool
}

func chave(t ticket.Ticket) string {
	return t.Placa + " " + t.Estavel.Format(time.RFC3339)
}

// Registra acrescenta o ticket ao turno.
func (tu *Turno) Registra(t ticket.Ticket) error {
	if tu.vistos == nil {
		tu.vistos = map[string]bool{}
	}
	k := chave(t)
	if tu.vistos[k] {
		return fmt.Errorf("%s: %w", k, ErrDuplicado)
	}
	tu.vistos[k] = true
	tu.tickets = append(tu.tickets, t)
	return nil
}

// Len diz quantos tickets o turno tem.
func (tu *Turno) Len() int {
	return len(tu.tickets)
}

// Pesos devolve os pesos do turno, na ordem de registro.
func (tu *Turno) Pesos() []int {
	r := make([]int, 0, len(tu.tickets))
	for _, t := range tu.tickets {
		r = append(r, t.Peso)
	}
	return r
}
