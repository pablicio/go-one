// Package bandeira fala com a API da Cerealista Bandeira.
package bandeira

import (
	"time"

	"leme/ticket"
)

// Terminal é o código do terminal de São Francisco na Bandeira.
const Terminal = "TGSF"

// Envio é o ticket no formato da API da Bandeira.
type Envio struct {
	Placa    string        `json:"placa"`
	PesadoEm time.Time     `json:"pesado_em"`
	PesoKg   int           `json:"peso_kg"`
	Terminal string        `json:"terminal"`
	Estado   ticket.Estado `json:"estado"`
}

// Resposta é o que a API da Bandeira devolve a cada envio.
type Resposta struct {
	Protocolo string `json:"protocolo"`
	Aceito    bool   `json:"aceito"`
	Motivo    string `json:"motivo"`
}

// DoTicket monta o envio a partir de um ticket pesado.
func DoTicket(t ticket.Ticket) Envio {
	return Envio{
		Placa:    t.Placa,
		PesadoEm: t.Estavel,
		PesoKg:   t.Peso,
		Terminal: Terminal,
		Estado:   t.Estado,
	}
}
