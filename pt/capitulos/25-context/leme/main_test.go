package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCancelaNaHora(t *testing.T) {
	lenta := &balancaDaCasa{leituras: 50, kg: 41005}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		time.Sleep(70 * time.Millisecond)
		cancel()
	}()
	inicio := time.Now()
	_, err := lenta.Le(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, queria context.Canceled", err)
	}
	if d := time.Since(inicio); d > 120*time.Millisecond {
		t.Errorf("voltou em %v, depois do cancel", d)
	}
}
