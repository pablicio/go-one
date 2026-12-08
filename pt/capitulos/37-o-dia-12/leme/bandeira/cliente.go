package bandeira

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"leme/ticket"
)

// Recusa é a resposta da Bandeira que não aceitou o ticket.
type Recusa struct {
	Codigo int
	Motivo string
}

func (r *Recusa) Error() string {
	return fmt.Sprintf("bandeira recusou (%d): %s",
		r.Codigo, r.Motivo)
}

// Cliente envia tickets para a API da Bandeira.
type Cliente struct {
	URL  string
	HTTP *http.Client
}

// Envia manda o ticket e devolve a resposta da Bandeira. Um
// ticket recusado volta como *Recusa.
func (c *Cliente) Envia(
	ctx context.Context, t ticket.Ticket,
) (Resposta, error) {
	corpo, err := json.Marshal(DoTicket(t))
	if err != nil {
		return Resposta{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.URL+"/tickets", bytes.NewReader(corpo))
	if err != nil {
		return Resposta{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", t.Chave())
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return Resposta{}, fmt.Errorf("enviando %s: %w",
			t.Placa, err)
	}
	defer resp.Body.Close()
	var r Resposta
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Resposta{}, fmt.Errorf("resposta de %s: %w",
			t.Placa, err)
	}
	if resp.StatusCode != http.StatusOK || !r.Aceito {
		return r, &Recusa{Codigo: resp.StatusCode,
			Motivo: r.Motivo}
	}
	return r, nil
}
