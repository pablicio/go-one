package main

import (
	"errors"
	"fmt"
	"time"

	"leme/ticket"
)

// ErrPrazo: a cláusula venceu antes de a balança estabilizar.
var ErrPrazo = errors.New("prazo da cláusula vencido")

type leitura struct {
	kg  int
	err error
}

func lePorTras(b Balanca) <-chan leitura {
	c := make(chan leitura, 1)
	go func() {
		kg, err := b.Le()
		c <- leitura{kg, err}
	}()
	return c
}

func pesoNoPrazo(b Balanca, prazo time.Duration) (int, error) {
	select {
	case l := <-lePorTras(b):
		return l.kg, l.err
	case <-time.After(prazo):
		return 0, fmt.Errorf("depois de %v: %w", prazo, ErrPrazo)
	}
}

func pesoComSleep(
	b Balanca, prazo time.Duration,
) (int, error) {
	c := lePorTras(b)
	time.Sleep(prazo)
	select {
	case l := <-c:
		return l.kg, l.err
	default:
		return 0, ErrPrazo
	}
}

func pesaNoPrazo(
	b Balanca, t *ticket.Ticket, prazo time.Duration,
) error {
	kg, err := pesoNoPrazo(b, prazo)
	if err != nil {
		return fmt.Errorf("%s: %w", t.Placa, err)
	}
	t.Pesa(kg)
	return nil
}

var ErrCancelado = errors.New("caminhão saiu da plataforma")

func pesoOuCancela(
	b Balanca, prazo time.Duration, cancelar <-chan struct{},
) (int, error) {
	select {
	case l := <-lePorTras(b):
		return l.kg, l.err
	case <-time.After(prazo):
		return 0, ErrPrazo
	case <-cancelar:
		return 0, ErrCancelado
	}
}
