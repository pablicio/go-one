#!/bin/sh
# Go One, 37-o-dia-12 (igual ao projeto final).
set -e
cd leme
go vet ./...
go test -count=1 ./...
go test -count=1 -v -run Dia12 .
CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -trimpath \
	-ldflags "-X main.versao=2026.08.11" -o leme-casa.exe .
go version -m leme-casa.exe | head -1
if [ "$(go env GOOS)" = windows ]; then
	./leme-casa.exe -versao
fi
rm -f leme-casa.exe
