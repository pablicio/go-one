package envio

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"leme/bandeira"
	"leme/ticket"
)

func TestReenviaParaNaRecusa(t *testing.T) {
	chamadas := 0
	s := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			chamadas++
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"motivo":"acima do limite"}`))
		}))
	defer s.Close()
	c := &bandeira.Cliente{URL: s.URL, HTTP: &http.Client{}}
	tk := ticket.Ticket{Placa: "RTA9C03", Peso: 61000}
	err := Reenvia(c, &tk)
	if err == nil || tk.Estado != ticket.Recusado || chamadas != 1 {
		t.Errorf("err=%v estado=%v chamadas=%d",
			err, tk.Estado, chamadas)
	}
}
