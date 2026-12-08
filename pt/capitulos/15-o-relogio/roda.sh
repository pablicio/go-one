#!/bin/sh
# Go One, 15-o-relogio
set -e
cd leme
go vet ./relogio ./atrasados ./prazoconst ./ticket
go run ./relogio
go run ./atrasados
# a constante sem tipo vira 15 nanossegundos
go run ./prazoconst
# falha: um int não é um time.Duration
go run ./erros/prazovar || echo "(erro esperado: o capítulo mostra esta falha)"
