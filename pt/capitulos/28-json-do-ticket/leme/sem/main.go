package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Estado int

const (
	Aguardando Estado = iota
	Pesado
)

type TicketCru struct {
	Placa    string
	Estavel  time.Time
	Peso     int
	Estado   Estado
	operador string
}

type Envio struct {
	Placa    string    `json:"placa"`
	PesadoEm time.Time `json:"pesado_em"`
	PesoKg   int       `json:"peso_kg,omitempty"`
	Terminal string    `json:"terminal"`
	Interno  string    `json:"-"`
}

type Resposta struct {
	Protocolo string `json:"protocolo"`
	Aceito    bool   `json:"aceito"`
}

func main() {
	fuso := time.FixedZone("-03", -3*3600)
	quando := time.Date(2026, time.April, 21, 4, 52, 10, 0, fuso)
	b, err := json.Marshal(TicketCru{"QHK4B21", quando, 38240,
		Pesado, "Irene"})
	fmt.Println(string(b), err)

	b, _ = json.Marshal(Envio{"QHK4B21", quando, 38240, "TGSF", "x"})
	fmt.Println(string(b))
	b, _ = json.Marshal(Envio{"PLT0000", quando, 0, "TGSF", "x"})
	fmt.Println(string(b))

}
