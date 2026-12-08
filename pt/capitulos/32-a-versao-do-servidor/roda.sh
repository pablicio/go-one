#!/bin/sh
# Go One, 32-a-versao-do-servidor
set -e
go version
cd leme
go run ./versao
EXE=./versao-bin
[ "$(go env GOOS)" = windows ] && EXE=./versao-bin.exe
go build -o $EXE ./versao
go version -m $EXE
rm -f $EXE
cd ../lingua
# falha: o go.mod diz 1.21, e o range sobre inteiro é da 1.22
go build -o /dev/null . || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../biblio
# compila e roda: a biblioteca padrão não é conferida pela linha go
go run .
# falha: o go vet aponta o wg.Go, que é da 1.25
go vet . || echo "(erro esperado: o capítulo mostra esta falha)"
