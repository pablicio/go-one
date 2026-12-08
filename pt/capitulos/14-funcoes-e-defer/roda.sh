#!/bin/sh
# Go One, 14-funcoes-e-defer
# No Windows, o arquivo deixado aberto não pode ser apagado; no Linux, pode.
set -e
cd leme
go run .
go run ./numerador
go run ./contagem
rm -f sem.txt
