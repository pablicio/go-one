// Package papel escreve o arquivo de texto que a Irene imprime.
package papel

import (
	"fmt"
	"io"
	"strings"

	"leme/ticket"
)

// Linha é a linha de um ticket no papel, com o peso em quilos.
func Linha(t ticket.Ticket) string {
	return fmt.Sprintf("%s  %-8s %7d kg",
		t.Estavel.Format("15:04"), t.Placa, t.Peso)
}

// Escreve o papel do turno em w: cabeçalho, uma linha por
// ticket e o total, sempre em quilos inteiros.
func Escreve(
	w io.Writer, dia string, tickets []ticket.Ticket,
) error {
	var b strings.Builder
	b.WriteString("TERMINAL GRÃOS SÃO FRANCISCO\n")
	fmt.Fprintf(&b, "Turno de %s\n\n", dia)
	total := 0
	for _, t := range tickets {
		b.WriteString(Linha(t) + "\n")
		total += t.Peso
	}
	palavra := "tickets"
	if len(tickets) == 1 {
		palavra = "ticket"
	}
	fmt.Fprintf(&b, "\n%d %s, %d kg\n",
		len(tickets), palavra, total)
	_, err := io.WriteString(w, b.String())
	return err
}
