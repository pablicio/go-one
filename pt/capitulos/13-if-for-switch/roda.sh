#!/bin/sh
# Go One, 13-if-for-switch
set -e
cd leme
go vet . ./classifica ./primeiro ./erros/hora
go run .
go run ./erros/hora
go run ./classifica
go run ./primeiro
# falha: if sem chave
go run ./erros/semchave || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: if com um inteiro
go run ./erros/naobool || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: o mesmo valor em dois case
go run ./erros/duplicado || echo "(erro esperado: o capítulo mostra esta falha)"
