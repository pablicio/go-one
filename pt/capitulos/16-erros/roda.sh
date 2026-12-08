#!/bin/sh
# Go One, 16-erros
set -e
cd leme
go vet ./...
go run .
go run ./pesodotexto
rm -f turno.txt
