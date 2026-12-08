package turno

import (
	"fmt"

	"leme/ticket"
)

func ExampleTurno_Registra() {
	var tu Turno
	t := ticket.Ticket{Placa: "QHK4B21", Peso: 38240}
	fmt.Println(tu.Registra(t))
	fmt.Println(tu.Registra(t))
	// Output:
	// <nil>
	// QHK4B21 0001-01-01T00:00:00Z: ticket já registrado
}
