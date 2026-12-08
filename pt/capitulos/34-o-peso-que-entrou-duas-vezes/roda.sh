#!/bin/sh
# Go One, 34-o-peso-que-entrou-duas-vezes
set -e
cd antigo
# a chave exata deixa a repesagem entrar
go run ./repesa
cd ../leme
go vet ./...
go run ./repesa
go run ./minuto
go test -count=1 -v ./turno
go run ./buffer
go run ./leitura
