package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRoda(t *testing.T) {
	dir := t.TempDir()
	boas := filepath.Join(dir, "boas.txt")
	os.WriteFile(boas, []byte("QHK4B21;04:52:10;38240\n"), 0o644)
	ruins := filepath.Join(dir, "ruins.txt")
	os.WriteFile(ruins, []byte("QHK4B21;04:52:10;38.240\n"), 0o644)

	casos := []struct {
		nome   string
		args   []string
		codigo int
		erro   string
	}{
		{"papel", []string{"-dia", "2026-04-24", boas}, 0, ""},
		{"ajuda", []string{"-h"}, 0, "Usage of leme"},
		{"sem dia", []string{boas}, 64, "uso:"},
		{"flag no fim", []string{boas, "-dia", "2026-04-24"},
			64, "uso:"},
		{"dia torto", []string{"-dia", "24/04", boas}, 64,
			"dia inválido"},
		{"sem arquivo", []string{"-dia", "2026-04-24",
			filepath.Join(dir, "nada.txt")}, 66, "não existe"},
		{"linhas ruins", []string{"-dia", "2026-04-24", ruins},
			65, "1 de 1 linhas ruins"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var saida, erros strings.Builder
			args := append([]string{"-trava",
				filepath.Join(dir, c.nome+".lock")}, c.args...)
			got := roda(args, &saida, &erros)
			if got != c.codigo {
				t.Errorf("código = %d, queria %d (%s)",
					got, c.codigo, erros.String())
			}
			if !strings.Contains(erros.String(), c.erro) {
				t.Errorf("erros = %q, queria %q",
					erros.String(), c.erro)
			}
		})
	}
}

func TestTravaOcupada(t *testing.T) {
	dir := t.TempDir()
	lock := filepath.Join(dir, "leme.lock")
	os.WriteFile(lock, []byte("1234\n"), 0o644)
	var saida, erros strings.Builder
	got := roda([]string{"-trava", lock, "-dia", "2026-05-04",
		"x.txt"}, &saida, &erros)
	if got != 75 || !strings.Contains(erros.String(), "já está") {
		t.Errorf("código %d, erros %q", got, erros.String())
	}
	if _, err := os.Stat(lock); err != nil {
		t.Errorf("a trava de outra leme sumiu: %v", err)
	}
}

func TestTravaEsquecida(t *testing.T) {
	lock := filepath.Join(t.TempDir(), "leme.lock")
	os.WriteFile(lock, []byte("1234\n"), 0o644)
	velho := time.Now().Add(-3 * time.Hour)
	os.Chtimes(lock, velho, velho)
	solta, err := trava(lock)
	if err != nil {
		t.Fatalf("trava esquecida não foi retomada: %v", err)
	}
	solta()
}
