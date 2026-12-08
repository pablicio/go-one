package main

import (
	"errors"
	"fmt"

	"leme/ticket"
)

// Balanca é qualquer coisa que dê o peso estável, em quilos.
type Balanca interface {
	Le() (int, error)
}

func pesa(b Balanca, t *ticket.Ticket) error {
	kg, err := b.Le()
	if err != nil {
		return fmt.Errorf("pesando %s: %w", t.Placa, err)
	}
	t.Pesa(kg)
	return nil
}

type balancaDeMentira struct {
	kg  int
	err error
}

func (b balancaDeMentira) Le() (int, error) {
	return b.kg, b.err
}

type balancaDaIrene struct {
	leituras []int
}

func (b *balancaDaIrene) Le() (int, error) {
	if len(b.leituras) == 0 {
		return 0, errors.New("balança sem leitura")
	}
	kg := b.leituras[0]
	b.leituras = b.leituras[1:]
	return kg, nil
}

type balancaRepetida struct {
	kg    int
	lidas int
}

func (b *balancaRepetida) Le() (int, error) {
	b.lidas++
	return b.kg, nil
}

type balancaInstavel struct {
	falhas int
	kg     int
}

func (b *balancaInstavel) Le() (int, error) {
	if b.falhas > 0 {
		b.falhas--
		return 0, errors.New("peso instável")
	}
	return b.kg, nil
}

func pesaComTentativas(
	b Balanca, t *ticket.Ticket, max int,
) error {
	var err error
	for i := 0; i < max; i++ {
		if err = pesa(b, t); err == nil {
			return nil
		}
	}
	return err
}
