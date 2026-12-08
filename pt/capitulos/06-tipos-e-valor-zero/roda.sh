#!/bin/sh
# Go One, 06-tipos-e-valor-zero
set -e
go run zero.go
go run falou.go
go run contas.go
go run saida.go
# falha: tipos que não combinam, int8 que transborda, meio quilo cortado
go run erros/tipos.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: := de novo num nome que já existe
go run erros/de-novo.go || echo "(erro esperado: o capítulo mostra esta falha)"
