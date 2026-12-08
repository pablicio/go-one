#!/bin/sh
# Go One, 35-o-context-cancelado
set -e
cd leme
go vet ./...
go run ./corte
go test -count=1 -v ./envio
go test -count=1 ./bandeira
