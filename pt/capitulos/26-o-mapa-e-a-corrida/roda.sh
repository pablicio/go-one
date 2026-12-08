#!/bin/sh
# Go One, 26-o-mapa-e-a-corrida
# O -race precisa de um compilador de C (gcc ou clang) e de
# CGO_ENABLED=1. No Linux e no macOS ele costuma já existir.
set -e
cd leme
go vet ./mapa ./contador ./contador2 ./protegido ./ticket ./turno
# falha: duas goroutines escrevendo no mesmo map
go run ./mapa || echo "(erro esperado: o capítulo mostra esta falha)"
go run ./contador
go run ./contador
go run ./protegido
# falha: o detector acha a corrida do contador e sai com 66
CGO_ENABLED=1 go run -race ./contador || echo "(erro esperado: o capítulo mostra esta falha)"
CGO_ENABLED=1 go run -race ./contador2
CGO_ENABLED=1 go run -race ./protegido
CGO_ENABLED=1 go test -count=1 -race ./turno
# falha: copiar um Turno copia a trava
go vet ./erros/copia || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../semtrava
# falha: o turno sem trava; quase sempre cai, às vezes passa
go test -count=1 -run Junto ./turno || echo "(erro esperado: o capítulo mostra esta falha)"
