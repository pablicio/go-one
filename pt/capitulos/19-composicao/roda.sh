#!/bin/sh
# Go One, 19-composicao
set -e
cd leme
go vet .
go run .
# falha: uma Pesagem não é um Ticket
go run ./erros/naoe || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: dois campos Peso incorporados
go run ./erros/ambiguo || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: a interface incorporada que ninguém preencheu
go run ./erros/vazio || echo "(erro esperado: o capítulo mostra esta falha)"
