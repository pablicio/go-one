// Package ticket monta o ticket da balança.
package ticket

import (
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Estado é a fase em que o ticket está.
type Estado int

const (
	Aguardando Estado = iota
	Pesado
	Enviado
	Recusado
)

var nomes = [...]string{
	"aguardando", "pesado", "enviado", "recusado",
}

// String devolve o nome do estado.
func (e Estado) String() string {
	if e < 0 || int(e) >= len(nomes) {
		return fmt.Sprintf("Estado(%d)", int(e))
	}
	return nomes[e]
}

// Prazo é o tempo que a cláusula dá depois que a balança estabiliza.
const Prazo = 15 * time.Second

// Ticket é o que a balança imprime e a Bandeira recebe.
type Ticket struct {
	Placa   string
	Estavel time.Time
	Peso    int
	Falou   bool
	Estado  Estado
}

// Linha devolve o ticket numa linha que a Talita lê.
func (t Ticket) Linha() string {
	return fmt.Sprintf("%s %s %d kg %s",
		t.Estavel.Format("15:04"), t.Placa, t.Peso, t.Estado)
}

// Atrasou diz se o envio passou do prazo da cláusula.
func (t Ticket) Atrasou(enviado time.Time) bool {
	return enviado.Sub(t.Estavel) > Prazo
}

// Pesa registra o peso que a balança informou.
func (t *Ticket) Pesa(kg int) {
	t.Peso = kg
	t.Falou = true
	t.Estado = Pesado
}

// Valida confere o ticket antes do envio.
func (t Ticket) Valida() error {
	if t.Placa == "" {
		return errors.New("ticket sem placa")
	}
	if !t.Falou {
		return fmt.Errorf("%s: a balança não falou", t.Placa)
	}
	if t.Peso < 0 {
		return fmt.Errorf("%s: peso negativo: %d kg",
			t.Placa, t.Peso)
	}
	return nil
}

// MarshalText escreve o estado pelo nome, no JSON e em
// qualquer formato de texto.
func (e Estado) MarshalText() ([]byte, error) {
	return []byte(e.String()), nil
}

// UnmarshalText lê o estado pelo nome, o caminho de volta do
// MarshalText.
func (e *Estado) UnmarshalText(b []byte) error {
	for i, n := range nomes {
		if n == string(b) {
			*e = Estado(i)
			return nil
		}
	}
	return fmt.Errorf("estado desconhecido: %q", b)
}

// LogValue diz ao slog como escrever um ticket: a hora da
// pesagem, a placa, o peso e o estado.
func (t Ticket) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("hora", t.Estavel.Format("15:04:05")),
		slog.String("placa", t.Placa),
		slog.Int("kg", t.Peso),
		slog.String("estado", t.Estado.String()),
	)
}

// Chave identifica a pesagem para a Bandeira: a placa e o
// instante em que a balança estabilizou, em UTC.
func (t Ticket) Chave() string {
	return t.Placa + "@" + t.Estavel.UTC().Format(time.RFC3339)
}
