#!/bin/sh
# Go One, 28-json-do-ticket
set -e
cd leme
go vet ./...
go run ./sem
go run .
go test -count=1 -v ./bandeira
