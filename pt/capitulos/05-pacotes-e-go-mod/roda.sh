#!/bin/sh
# Go One, 05-pacotes-e-go-mod
set -e
cd leme
cat go.mod
go run .
go run ./conferencia
go list ./...
go doc ./peso
# falha: main.go sozinho não vê a função do ticket.go
go run main.go || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../erros/dois-main
# falha: dois main no mesmo pacote
go run . || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../linha-nova
# falha: o go.mod pede uma linha mais nova que a da máquina
GOTOOLCHAIN=local go run . || echo "(erro esperado: o capítulo mostra esta falha)"
