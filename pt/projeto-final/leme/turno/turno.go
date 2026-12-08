// Package turno guarda os tickets pesados num turno.
package turno

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"leme/ticket"
)

// ErrDuplicado é o registro de uma pesagem que o turno já tem.
var ErrDuplicado = errors.New("pesagem já registrada")

// JanelaDeRepesagem é o tempo em que uma nova pesagem da mesma
// placa é a mesma pesagem: o motorista recuou e subiu de novo.
const JanelaDeRepesagem = 3 * time.Minute

// Turno é a lista dos tickets de um turno, sem repetição.
type Turno struct {
	mu      sync.Mutex
	tickets []ticket.Ticket
	ultimo  map[string]time.Time
}

// Registra acrescenta o ticket ao turno, ou recusa com
// ErrDuplicado se a mesma placa pesou há menos que a janela.
func (tu *Turno) Registra(t ticket.Ticket) error {
	tu.mu.Lock()
	defer tu.mu.Unlock()
	if tu.ultimo == nil {
		tu.ultimo = map[string]time.Time{}
	}
	if antes, ok := tu.ultimo[t.Placa]; ok {
		d := t.Estavel.Sub(antes).Abs()
		if d < JanelaDeRepesagem {
			return fmt.Errorf("%s pesou de novo %v depois: %w",
				t.Placa, d, ErrDuplicado)
		}
	}
	tu.ultimo[t.Placa] = t.Estavel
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

// Tickets devolve uma cópia dos tickets do turno, na ordem de
// registro.
func (tu *Turno) Tickets() []ticket.Ticket {
	tu.mu.Lock()
	defer tu.mu.Unlock()
	return slices.Clone(tu.tickets)
}
