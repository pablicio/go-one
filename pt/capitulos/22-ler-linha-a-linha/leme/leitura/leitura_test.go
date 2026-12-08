package leitura

import (
	"strings"
	"testing"
	"time"
)

func TestLe(t *testing.T) {
	dia := time.Date(2026, time.April, 13, 0, 0, 0, 0, time.UTC)
	entrada := "\ufeffQHK4B21;04:52:10;38240\r\n" +
		"RTA9C03;05:17:03;41.005\r\n" +
		"\r\n" +
		"MLP2D44;05:40:00\r\n" +
		"BRA2E19;06:01:30;39880\r\n"
	tickets, err := Le(strings.NewReader(entrada), dia)
	if len(tickets) != 2 {
		t.Fatalf("%d tickets, queria 2", len(tickets))
	}
	if tickets[0].Placa != "QHK4B21" || tickets[1].Peso != 39880 {
		t.Errorf("tickets = %+v", tickets)
	}
	if err == nil {
		t.Fatal("queria as linhas 2 e 4 recusadas")
	}
	for _, s := range []string{"linha 2:", "linha 4:"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("erro sem %q: %v", s, err)
		}
	}
}
