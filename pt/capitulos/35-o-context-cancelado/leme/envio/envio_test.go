package envio

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"leme/bandeira"
	"leme/ticket"
)

// falsa grava cada chave uma vez, depois de processar, mesmo que
// o cliente já tenha desistido de esperar.
type falsa struct {
	mu       sync.Mutex
	gravados map[string]int
	demora   time.Duration
}

func (f *falsa) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var e bandeira.Envio
	json.NewDecoder(r.Body).Decode(&e)
	time.Sleep(f.demora)
	f.mu.Lock()
	if f.gravados[r.Header.Get("Idempotency-Key")] == 0 {
		f.gravados[r.Header.Get("Idempotency-Key")]++
	}
	f.mu.Unlock()
	json.NewEncoder(w).Encode(bandeira.Resposta{
		Protocolo: "BND-" + e.Placa, Aceito: true})
}

func (f *falsa) total() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, v := range f.gravados {
		n += v
	}
	return n
}

func TestCorteEReenvio(t *testing.T) {
	f := &falsa{gravados: map[string]int{},
		demora: 200 * time.Millisecond}
	s := httptest.NewServer(f)
	defer s.Close()
	c := &bandeira.Cliente{URL: s.URL, HTTP: &http.Client{}}
	tk := ticket.Ticket{Placa: "QHK4B21", Peso: 38240,
		Estado: ticket.Pesado,
		Estavel: time.Date(2026, 4, 30, 4, 52, 10, 0,
			time.UTC)}

	ctx, cancel := context.WithTimeout(context.Background(),
		100*time.Millisecond)
	err := Ticket(ctx, c, &tk)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v", err)
	}
	if tk.Estado != ticket.Pesado {
		t.Errorf("estado = %v depois do corte", tk.Estado)
	}

	time.Sleep(150 * time.Millisecond)
	if err := Ticket(context.Background(), c, &tk); err != nil {
		t.Fatal(err)
	}
	if tk.Estado != ticket.Enviado {
		t.Errorf("estado = %v depois do reenvio", tk.Estado)
	}
	if n := f.total(); n != 1 {
		t.Errorf("a Bandeira gravou %d, queria 1", n)
	}
}
