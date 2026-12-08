package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
			got := roda(c.args, &saida, &erros)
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
