package turno

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"leme/ticket"
)

func TestRegistraJunto(t *testing.T) {
	var tu Turno
	var wg sync.WaitGroup
	inicio := time.Date(2026, time.April, 17, 4, 50, 0, 0,
		time.UTC)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				tk := ticket.Ticket{
					Placa: fmt.Sprintf("BAL%d", i),
					Estavel: inicio.Add(
						time.Duration(j) * time.Second),
				}
				tu.Registra(tk)
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 50; j++ {
			tu.Ultimo()
		}
	}()
	wg.Wait()
	if tu.Len() != 100 {
		t.Errorf("Len() = %d, queria 100", tu.Len())
	}
}
