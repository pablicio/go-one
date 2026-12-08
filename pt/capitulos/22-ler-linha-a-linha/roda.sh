#!/bin/sh
# Go One, 22-ler-linha-a-linha
# Os dois arquivos da balança são criados aqui, byte a byte, para que
# o \r\n do Windows e a marca \ufeff do Excel cheguem intactos.
set -e
cd leme
printf 'QHK4B21;04:52:10;38240\r\nRTA9C03;05:17:03;41005\r\nMLP2D44;05:40:00;512\r\n' > leituras.txt
printf '\357\273\277QHK4B21;04:52:10;38240\nRTA9C03;5:17:03;41.005\n\nMLP2D44;05:40:00\n' > leituras-ruins.txt
go vet ./...
go test -count=1 ./leitura
go run .
cd descobertas
go run .
