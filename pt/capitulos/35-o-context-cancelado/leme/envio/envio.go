// Package envio leva o ticket pesado até a Bandeira e só o
// marca como enviado quando a resposta chega.
package envio

import (
	"context"
	"errors"
	"fmt"

	"leme/bandeira"
	"leme/ticket"
)

// Ticket envia t e muda o estado conforme a resposta:
// Enviado se a Bandeira aceitou, Recusado se recusou, e
// Pesado, como estava, se a resposta não chegou, para ser
// reenviado.
func Ticket(
	ctx context.Context, c *bandeira.Cliente, t *ticket.Ticket,
) error {
	_, err := c.Envia(ctx, *t)
	var r *bandeira.Recusa
	switch {
	case err == nil:
		t.Estado = ticket.Enviado
	case errors.As(err, &r):
		t.Estado = ticket.Recusado
	}
	return err
}

// Reenvia tenta até três vezes, com o prazo da cláusula em cada
// tentativa, e para no aceite ou na recusa.
func Reenvia(c *bandeira.Cliente, t *ticket.Ticket) error {
	var err error
	for i := 0; i < 3; i++ {
		ctx, cancel := context.WithTimeout(
			context.Background(), ticket.Prazo)
		err = Ticket(ctx, c, t)
		cancel()
		if err == nil || t.Estado == ticket.Recusado {
			return err
		}
	}
	return fmt.Errorf("%s: três tentativas sem resposta: %w",
		t.Placa, err)
}
