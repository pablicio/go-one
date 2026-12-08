#!/bin/sh
# Go One, 23-goroutines-e-o-canal
# Os tempos são curtos de propósito: o prazo da cláusula, 15 segundos,
# entra como parâmetro, e os exemplos usam milissegundos.
set -e
cd leme
go vet ./sozinha ./encontro ./prazos ./empate
go run ./sozinha
go run ./encontro
go run ./prazos
# o empate muda de uma execução para outra
go run ./empate
# falha: receber num canal em que ninguém vai enviar
go run ./deadlock || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: receber num canal só de envio
go run ./direcao || echo "(erro esperado: o capítulo mostra esta falha)"
