#!/bin/sh
# Go One, 09-structs-e-metodos
set -e
cd leme
go vet ./...
go run .
cd ../erros/campo
# falha: campo com minúscula não sai do pacote
go run . || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../poucos
# falha: literal sem nomes, com campos de menos
go run . || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../nome
# falha: nome de campo errado
go run . || echo "(erro esperado: o capítulo mostra esta falha)"
