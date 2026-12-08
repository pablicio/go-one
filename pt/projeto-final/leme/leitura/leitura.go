// Package leitura lê o arquivo de leituras que a balança exporta.
package leitura

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"leme/ticket"
)

// Le lê uma pesagem por linha, no formato PLACA;HH:MM:SS;KG,
// e devolve os tickets das linhas boas e um erro com cada
// linha ruim.
func Le(r io.Reader, dia time.Time) ([]ticket.Ticket, error) {
	var tickets []ticket.Ticket
	var ruins []error
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		linha := sc.Text()
		if n == 1 {
			linha = strings.TrimPrefix(linha, "\ufeff")
		}
		if strings.TrimSpace(linha) == "" {
			continue
		}
		t, err := linhaParaTicket(linha, dia)
		if err != nil {
			ruins = append(ruins,
				fmt.Errorf("linha %d: %w", n, err))
			continue
		}
		tickets = append(tickets, t)
	}
	if err := sc.Err(); err != nil {
		return tickets, fmt.Errorf("lendo: %w", err)
	}
	return tickets, errors.Join(ruins...)
}

func linhaParaTicket(linha string, dia time.Time) (ticket.Ticket, error) {
	campos := strings.Split(linha, ";")
	if len(campos) != 3 {
		return ticket.Ticket{}, fmt.Errorf(
			"%d campos, queria 3: %q", len(campos), linha)
	}
	h, err := time.Parse("15:04:05", campos[1])
	if err != nil {
		return ticket.Ticket{}, err
	}
	kg, err := strconv.Atoi(campos[2])
	if err != nil {
		return ticket.Ticket{}, err
	}
	quando := time.Date(dia.Year(), dia.Month(), dia.Day(),
		h.Hour(), h.Minute(), h.Second(), 0, dia.Location())
	t := ticket.Ticket{Placa: campos[0], Estavel: quando}
	t.Pesa(kg)
	return t, nil
}
