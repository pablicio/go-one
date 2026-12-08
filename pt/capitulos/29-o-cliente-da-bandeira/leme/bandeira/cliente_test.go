package bandeira

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"leme/ticket"
)

// falsa é uma Bandeira de mentira: aceita, recusa acima de
// 57000 kg, e demora na placa LENTA00.
func falsa() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			var e Envio
			err := json.NewDecoder(r.Body).Decode(&e)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if e.Placa == "LENTA00" {
				time.Sleep(300 * time.Millisecond)
			}
			if e.PesoKg > 57000 {
				w.WriteHeader(http.StatusUnprocessableEntity)
				json.NewEncoder(w).Encode(Resposta{
					Motivo: "acima do limite"})
				return
			}
			json.NewEncoder(w).Encode(Resposta{
				Protocolo: "BND-" + e.Placa, Aceito: true})
		}))
}

func TestEnvia(t *testing.T) {
	s := falsa()
	defer s.Close()
	c := &Cliente{URL: s.URL,
		HTTP: &http.Client{Timeout: 150 * time.Millisecond}}
	ctx := context.Background()

	r, err := c.Envia(ctx, ticket.Ticket{Placa: "QHK4B21",
		Peso: 38240})
	if err != nil || r.Protocolo != "BND-QHK4B21" {
		t.Errorf("aceito: %+v %v", r, err)
	}

	_, err = c.Envia(ctx, ticket.Ticket{Placa: "RTA9C03",
		Peso: 61000})
	var rec *Recusa
	if !errors.As(err, &rec) || rec.Codigo != 422 {
		t.Errorf("recusa: %v", err)
	}

	_, err = c.Envia(ctx, ticket.Ticket{Placa: "LENTA00"})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("prazo: %v", err)
	}
	t.Log(err)
}
