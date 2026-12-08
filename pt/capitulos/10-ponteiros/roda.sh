#!/bin/sh
# Go One, 10-ponteiros
set -e
cd leme
go run .
go run ./maior
# falha: método de ponteiro chamado num literal
go run ./erros/literal || echo "(erro esperado: o capítulo mostra esta falha)"
# o receptor de valor compila, roda e não muda nada: imprime 38240
go run ./erros/receptor
go vet ./erros/receptor
# falha: o campo de um ponteiro nil
go run ./erros/nil || echo "(erro esperado: o capítulo mostra esta falha)"
