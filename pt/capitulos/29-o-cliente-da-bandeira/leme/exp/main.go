package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"

	"leme/bandeira"
	"leme/ticket"
)

func main() {
	falsa := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			var e bandeira.Envio
			if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
				http.Error(w, "json inválido", http.StatusBadRequest)
				return
			}
			if e.Placa == "LENTA00" {
				time.Sleep(300 * time.Millisecond)
			}
			if e.PesoKg > 57000 {
				w.WriteHeader(http.StatusUnprocessableEntity)
				json.NewEncoder(w).Encode(bandeira.Resposta{
					Aceito: false, Motivo: "acima do limite"})
				return
			}
			json.NewEncoder(w).Encode(bandeira.Resposta{
				Protocolo: "BND-" + e.Placa, Aceito: true})
		}))
	defer falsa.Close()
	fmt.Println(falsa.URL[:17])

	posta := func(c *http.Client, e bandeira.Envio) {
		b, _ := json.Marshal(e)
		inicio := time.Now()
		resp, err := c.Post(falsa.URL+"/tickets", "application/json",
			bytes.NewReader(b))
		d := time.Since(inicio).Round(10 * time.Millisecond)
		if err != nil {
			fmt.Println("erro:", err, d)
			return
		}
		defer resp.Body.Close()
		corpo, _ := io.ReadAll(resp.Body)
		fmt.Printf("%d %s %q %v\n", resp.StatusCode, resp.Status,
			bytes.TrimSpace(corpo), d)
	}
	semPrazo := &http.Client{}
	comPrazo := &http.Client{Timeout: 150 * time.Millisecond}
	posta(semPrazo, bandeira.Envio{Placa: "QHK4B21", PesoKg: 38240})
	posta(semPrazo, bandeira.Envio{Placa: "RTA9C03", PesoKg: 61000})
	posta(semPrazo, bandeira.Envio{Placa: "LENTA00", PesoKg: 38240})
	posta(comPrazo, bandeira.Envio{Placa: "LENTA00", PesoKg: 38240})

	ctx, cancel := context.WithTimeout(context.Background(),
		100*time.Millisecond)
	defer cancel()
	b, _ := json.Marshal(bandeira.Envio{Placa: "LENTA00"})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost,
		falsa.URL+"/tickets", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	_, err := semPrazo.Do(req)
	fmt.Println(err)

	_, err = semPrazo.Get("http://127.0.0.1:1/tickets")
	fmt.Println(err)
	fmt.Println(http.DefaultClient.Timeout)

	c := &bandeira.Cliente{URL: falsa.URL, HTTP: comPrazo}
	velho := ticket.Ticket{Placa: "QHK4B21", Peso: 38240,
		Estavel: time.Now().Add(-20 * time.Second)}
	_, err = enviaNoPrazo(c, velho)
	fmt.Println(err)
}

func enviaNoPrazo(
	c *bandeira.Cliente, t ticket.Ticket,
) (bandeira.Resposta, error) {
	ctx, cancel := context.WithDeadline(context.Background(),
		t.Estavel.Add(ticket.Prazo))
	defer cancel()
	return c.Envia(ctx, t)
}
