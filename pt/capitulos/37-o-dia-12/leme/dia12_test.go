package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"leme/bandeira"
)

// TestDia12 é a manhã do dia 12 em miniatura: três
// leituras, uma delas a repesagem do QHK4B21; o papel e a
// Bandeira têm de dizer os mesmos dois tickets, com os
// mesmos inteiros.
func TestDia12(t *testing.T) {
	var mu sync.Mutex
	recebidos := map[string]int{}
	s := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			var e bandeira.Envio
			json.NewDecoder(r.Body).Decode(&e)
			mu.Lock()
			recebidos[e.Placa] = e.PesoKg
			mu.Unlock()
			json.NewEncoder(w).Encode(bandeira.Resposta{
				Protocolo: "BND-" + e.Placa, Aceito: true})
		}))
	defer s.Close()

	dir := t.TempDir()
	leituras := filepath.Join(dir, "leituras.txt")
	os.WriteFile(leituras, []byte(
		"QHK4B21;04:52:10;38240\r\n"+
			"QHK4B21;04:52:41;38250\r\n"+
			"RTA9C03;05:17:03;41005\r\n"), 0o644)

	var saida, erros strings.Builder
	trava := filepath.Join(dir, "l.lock")
	codigo := roda([]string{"-trava", trava, "-bandeira", s.URL,
		"-dia", "2026-08-12", leituras}, &saida, &erros)
	if codigo != 0 {
		t.Fatalf("código %d: %s", codigo, erros.String())
	}
	papel := map[string]int{}
	for _, l := range strings.Split(saida.String(), "\n") {
		c := strings.Fields(l)
		if len(c) == 4 && c[3] == "kg" && strings.Contains(c[0], ":") {
			kg, _ := strconv.Atoi(c[2])
			papel[c[1]] = kg
		}
	}
	if len(papel) != 2 || len(recebidos) != 2 {
		t.Fatalf("papel %v, bandeira %v", papel, recebidos)
	}
	for placa, kg := range papel {
		if recebidos[placa] != kg {
			t.Errorf("%s: papel %d, bandeira %d",
				placa, kg, recebidos[placa])
		}
	}
	t.Log(saida.String())
	t.Log(erros.String())
}
