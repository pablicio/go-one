package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"leme/bandeira"
	"leme/ticket"
)

func main() {
	fuso := time.FixedZone("-03", -3*3600)
	t := ticket.Ticket{Placa: "QHK4B21",
		Estavel: time.Date(2026, 4, 21, 4, 52, 10, 0, fuso)}
	t.Pesa(38240)
	b, _ := json.MarshalIndent(bandeira.DoTicket(t), "", "  ")
	fmt.Println(string(b))

	var r bandeira.Resposta
	err := json.Unmarshal([]byte(
		`{"protocolo":"BND-20260421-0817","aceito":true,"fila":3}`), &r)
	fmt.Printf("%+v %v\n", r, err)
	err = json.Unmarshal([]byte(`{"protocolo":817,"aceito":true}`), &r)
	fmt.Println(err)
	err = json.Unmarshal([]byte(`{"protocolo":"BND"`), &r)
	fmt.Println(err)
	d := json.NewDecoder(strings.NewReader(
		`{"protocolo":"BND-1","aceito":true,"fila":3}`))
	d.DisallowUnknownFields()
	var r2 bandeira.Resposta
	fmt.Println(d.Decode(&r2))
	var r3 bandeira.Resposta
	json.Unmarshal([]byte(`{"protocolo":"BND-2","aceito":false,`+
		`"motivo":"acima do limite"}`), &r3)
	fmt.Printf("%+v\n", r3)
}
