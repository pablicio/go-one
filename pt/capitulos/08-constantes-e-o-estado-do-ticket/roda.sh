#!/bin/sh
# Go One, 08-constantes-e-o-estado-do-ticket
set -e
go run estado.go
go run ./multa
# falha: uma constante não muda
go run erros/muda.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: dois elevado a cem não cabe num int
go run erros/grande.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: quilos com reais não se somam
go run erros/soma.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: posição 7 numa lista de 4 nomes
go run erros/indice.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: quilos onde se esperam segundos
go run ./erros/segundos || echo "(erro esperado: o capítulo mostra esta falha)"
