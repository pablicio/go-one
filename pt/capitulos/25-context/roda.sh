#!/bin/sh
# Go One, 25-context
set -e
cd leme
go vet . ./ticket
go run .
go test -count=1 -v .
# falha: o go vet aponta o cancel jogado fora
go vet ./erros/semcancel || echo "(erro esperado: o capítulo mostra esta falha)"
