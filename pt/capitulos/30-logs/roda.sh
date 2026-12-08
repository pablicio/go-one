#!/bin/sh
# Go One, 30-logs
# As datas que o log escreve são as da máquina em que ele roda.
set -e
cd leme
go vet ./...
go run ./velho
# falha: o log.Fatal sai sem rodar o defer, e o papel fica vazio
go run ./fatal || echo "(erro esperado: o capítulo mostra esta falha)"
wc -c papel.txt
rm -f papel.txt
go run ./novo
go run ./turno30
go test -count=1 -v ./turno30
