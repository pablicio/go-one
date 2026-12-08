#!/bin/sh
# Go One, 12-maps
set -e
cd leme
go vet . ./ordem ./painel ./turno
go run .
go run ./ordem
go run ./ordem
go run ./ordem
go run ./painel
go run ./turno
# falha: escrever num map que ninguém criou
go run ./erros/nil || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: campo de um struct guardado no map
go run ./erros/campo || echo "(erro esperado: o capítulo mostra esta falha)"
