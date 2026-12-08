#!/bin/sh
# Go One, 11-slices
set -e
cd leme
go vet . ./pesados ./erros/registra
go run .
go run ./erros/registra
go run ./pesados
# falha: o append cujo resultado ninguém guarda
go run ./erros/append || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: posição 5 numa lista de 3
go run ./erros/indice || echo "(erro esperado: o capítulo mostra esta falha)"
