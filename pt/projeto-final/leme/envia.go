package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"leme/bandeira"
	"leme/envio"
	"leme/ticket"
)

// enviaTurno manda os tickets à Bandeira, três de cada vez, cada
// um com o prazo da cláusula, e diz quantos foram, quantos
// voltaram recusados e quantos ficaram sem resposta.
func enviaTurno(url string, tickets []ticket.Ticket, erros io.Writer) {
	c := &bandeira.Cliente{URL: url,
		HTTP: &http.Client{Timeout: 30 * time.Second}}
	vaga := make(chan struct{}, 3)
	var mu sync.Mutex
	conta := map[ticket.Estado]int{}
	var wg sync.WaitGroup
	for i := range tickets {
		wg.Go(func() {
			vaga <- struct{}{}
			defer func() { <-vaga }()
			t := &tickets[i]
			ctx, cancel := context.WithTimeout(
				context.Background(), ticket.Prazo)
			defer cancel()
			err := envio.Ticket(ctx, c, t)
			mu.Lock()
			defer mu.Unlock()
			conta[t.Estado]++
			if err != nil {
				fmt.Fprintln(erros, "leme:", err)
			}
		})
	}
	wg.Wait()
	fmt.Fprintf(erros, "leme: %d enviados, %d recusados, "+
		"%d sem resposta\n", conta[ticket.Enviado],
		conta[ticket.Recusado], conta[ticket.Pesado])
}
