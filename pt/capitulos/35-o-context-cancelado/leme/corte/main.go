package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"time"

	"leme/bandeira"
	"leme/ticket"
)

// bandeiraFalsa grava o ticket depois de "processar" por um
// tempo, e conta quantas vezes cada chave foi gravada.
type bandeiraFalsa struct {
	mu       sync.Mutex
	gravados map[string]int
	demora   time.Duration
	desiste  bool
	usaChave bool
}

func (b *bandeiraFalsa) ServeHTTP(
	w http.ResponseWriter, r *http.Request,
) {
	var e bandeira.Envio
	json.NewDecoder(r.Body).Decode(&e)
	select {
	case <-time.After(b.demora):
	case <-r.Context().Done():
		if b.desiste {
			return
		}
	}
	chave := e.Placa
	if b.usaChave {
		chave = r.Header.Get("Idempotency-Key")
	}
	b.mu.Lock()
	b.gravados[chave]++
	n := b.gravados[chave]
	b.mu.Unlock()
	if b.usaChave && n > 1 {
		b.mu.Lock()
		b.gravados[chave] = 1
		b.mu.Unlock()
	}
	json.NewEncoder(w).Encode(bandeira.Resposta{
		Protocolo: "BND-" + e.Placa, Aceito: true})
}

// enviaErrado marca o ticket como enviado antes da resposta.
func enviaErrado(
	ctx context.Context, c *bandeira.Cliente, t *ticket.Ticket,
) {
	t.Estado = ticket.Enviado
	c.Envia(ctx, *t)
}

func main() {
	tk := ticket.Ticket{Placa: "QHK4B21", Peso: 38240,
		Estavel: time.Date(2026, 4, 30, 4, 52, 10, 0, time.UTC)}
	for _, desiste := range []bool{true, false} {
		bf := &bandeiraFalsa{gravados: map[string]int{},
			demora: 200 * time.Millisecond, desiste: desiste}
		s := httptest.NewServer(bf)
		c := &bandeira.Cliente{URL: s.URL, HTTP: &http.Client{}}
		ctx, cancel := context.WithTimeout(context.Background(),
			100*time.Millisecond)
		_, err := c.Envia(ctx, tk)
		cancel()
		fmt.Println("leme:", err != nil,
			errors.Is(err, context.DeadlineExceeded))
		time.Sleep(250 * time.Millisecond)
		bf.mu.Lock()
		fmt.Println("bandeira gravou:", bf.gravados)
		bf.mu.Unlock()
		_, err = c.Envia(context.Background(), tk)
		time.Sleep(50 * time.Millisecond)
		bf.mu.Lock()
		fmt.Println("depois do reenvio:", err, bf.gravados)
		bf.mu.Unlock()
		s.Close()
	}

	bf := &bandeiraFalsa{gravados: map[string]int{},
		demora: 200 * time.Millisecond, desiste: true}
	s := httptest.NewServer(bf)
	defer s.Close()
	c := &bandeira.Cliente{URL: s.URL, HTTP: &http.Client{}}
	ctx, cancel := context.WithTimeout(context.Background(),
		100*time.Millisecond)
	defer cancel()
	x := tk
	enviaErrado(ctx, c, &x)
	time.Sleep(250 * time.Millisecond)
	bf.mu.Lock()
	fmt.Println("sala:", x.Estado, "bandeira:", len(bf.gravados))
	bf.mu.Unlock()
}
