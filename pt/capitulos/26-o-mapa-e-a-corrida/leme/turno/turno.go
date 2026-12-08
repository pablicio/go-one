// Package turno guarda os tickets pesados num turno.
package turno

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"leme/ticket"
)

// ErrDuplicado é o registro de um ticket que o turno já tem.
var ErrDuplicado = errors.New("ticket já registrado")

// Turno é a lista dos tickets de um turno, sem repetição.
type Turno struct {
	mu      sync.Mutex
	tickets []ticket.Ticket
	vistos  map[string]bool
}

func chave(t ticket.Ticket) string {
	return t.Placa + " " + t.Estavel.Format(time.RFC3339)
}

// Registra acrescenta o ticket ao turno.
func (tu *Turno) Registra(t ticket.Ticket) error {
	tu.mu.Lock()
	defer tu.mu.Unlock()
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
	tu.mu.Lock()
	defer tu.mu.Unlock()
	return len(tu.tickets)
}

// Pesos devolve os pesos do turno, na ordem de registro.
func (tu *Turno) Pesos() []int {
	tu.mu.Lock()
	defer tu.mu.Unlock()
	r := make([]int, 0, len(tu.tickets))
	for _, t := range tu.tickets {
		r = append(r, t.Peso)
	}
	return r
}

// Ultimo devolve o último ticket registrado no turno.
func (tu *Turno) Ultimo() (ticket.Ticket, bool) {
	tu.mu.Lock()
	defer tu.mu.Unlock()
	if len(tu.tickets) == 0 {
		return ticket.Ticket{}, false
	}
	return tu.tickets[len(tu.tickets)-1], true
}
