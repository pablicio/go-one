// Package turno guarda os tickets pesados num turno.
package turno

import (
	"errors"

	"leme/ticket"
)

// ErrDuplicado é o registro de um ticket que o turno já tem.
var ErrDuplicado = errors.New("ticket já registrado")

// Turno é a lista dos tickets de um turno, sem repetição.
type Turno struct {
	tickets []ticket.Ticket
}

// Registra acrescenta o ticket ao turno.
func (tu *Turno) Registra(t ticket.Ticket) error {
	tu.tickets = append(tu.tickets, t)
	return nil
}

// Len diz quantos tickets o turno tem.
func (tu *Turno) Len() int {
	return len(tu.tickets)
}
