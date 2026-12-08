package ticket

import "testing"

func TestValida(t *testing.T) {
	casos := []struct {
		nome   string
		t      Ticket
		falhar bool
	}{
		{"bom", Ticket{Placa: "QHK4B21", Falou: true}, false},
		{"sem placa", Ticket{Falou: true}, true},
		{"não falou", Ticket{Placa: "QHK4B21"}, true},
		{"negativo", Ticket{Placa: "X", Falou: true, Peso: -1},
			true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := c.t.Valida()
			if (err != nil) != c.falhar {
				t.Errorf("Valida() = %v, falhar = %v",
					err, c.falhar)
			}
		})
	}
}
