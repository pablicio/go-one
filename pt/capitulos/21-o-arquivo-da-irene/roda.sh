#!/bin/sh
# Go One, 21-o-arquivo-da-irene
set -e
cd leme
go vet ./...
go test -count=1 -v ./papel
go run .
rm -f sem-flush.txt com-flush.txt direto.txt papel.txt
cd ../erros/toneladas
# falha: o papel em toneladas não passa nos dois testes
go test -count=1 ./papel || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../verbo
# falha: o go test recusa o Printf com o verbo trocado
go test -count=1 ./papel || echo "(erro esperado: o capítulo mostra esta falha)"
