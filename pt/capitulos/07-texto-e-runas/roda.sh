#!/bin/sh
# Go One, 07-texto-e-runas
set -e
go run texto.go
go run corte.go
go run campos.go
go run coluna.go
# falha: uma string não muda depois de criada
go run erros/muda.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: texto e número não se somam
go run erros/soma.go || echo "(erro esperado: o capítulo mostra esta falha)"
