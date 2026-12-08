package main

import (
	"time"
)

// Balanca é qualquer coisa que dê o peso estável, em quilos.
type Balanca interface {
	Le() (int, error)
}

// balancaLenta demora para estabilizar, como a de verdade.
type balancaLenta struct {
	em time.Duration
	kg int
}

func (b balancaLenta) Le() (int, error) {
	time.Sleep(b.em)
	return b.kg, nil
}
