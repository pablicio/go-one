// Package ticket monta o ticket da balança.
package ticket

import "fmt"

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

// Ticket é o que a balança imprime e a Bandeira recebe.
type Ticket struct {
	Placa  string
	Hora   string
	Peso   int
	Falou  bool
	Estado Estado
}

// Linha devolve o ticket numa linha que a Talita lê.
func (t Ticket) Linha() string {
	return fmt.Sprintf("%s %s %d kg %s",
		t.Hora, t.Placa, t.Peso, t.Estado)
}

// Pronto diz se o ticket pode ir para o papel.
func (t Ticket) Pronto() bool {
	return t.Falou && t.Estado != Aguardando
}

// Pesa registra o peso que a balança informou.
func (t *Ticket) Pesa(kg int) {
	t.Peso = kg
	t.Falou = true
	t.Estado = Pesado
}

// Novo devolve um ticket aguardando a balança.
func Novo(placa, hora string) *Ticket {
	return &Ticket{Placa: placa, Hora: hora}
}
