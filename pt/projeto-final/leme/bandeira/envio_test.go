package bandeira

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"leme/ticket"
)

func TestPesoZeroVai(t *testing.T) {
	tk := ticket.Ticket{Placa: "PLT0000", Falou: true}
	b, err := json.Marshal(DoTicket(tk))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"peso_kg":0`) {
		t.Errorf("sem peso_kg: %s", b)
	}
}

func TestJSONDoEnvio(t *testing.T) {
	fuso := time.FixedZone("-03", -3*60*60)
	tk := ticket.Ticket{Placa: "QHK4B21", Peso: 38240,
		Falou: true, Estado: ticket.Pesado,
		Estavel: time.Date(2026, 4, 21, 4, 52, 10, 0, fuso)}
	b, err := json.Marshal(DoTicket(tk))
	if err != nil {
		t.Fatal(err)
	}
	queria := `{"placa":"QHK4B21",` +
		`"pesado_em":"2026-04-21T04:52:10-03:00",` +
		`"peso_kg":38240,"terminal":"TGSF","estado":"pesado"}`
	if string(b) != queria {
		t.Errorf("JSON:\n%s\nqueria:\n%s", b, queria)
	}
}
