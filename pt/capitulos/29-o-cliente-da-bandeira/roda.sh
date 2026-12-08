#!/bin/sh
# Go One, 29-o-cliente-da-bandeira
# A Bandeira daqui é de mentira: um httptest.Server na própria máquina.
set -e
cd leme
go vet ./...
go run ./exp
go test -count=1 -v ./bandeira
