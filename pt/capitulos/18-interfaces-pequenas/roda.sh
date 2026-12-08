#!/bin/sh
# Go One, 18-interfaces-pequenas
set -e
cd leme
go vet .
go run .
# falha: o método com o nome errado
go run ./erros/semle || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: o receptor ponteiro passado por valor
go run ./erros/ponteiro || echo "(erro esperado: o capítulo mostra esta falha)"
