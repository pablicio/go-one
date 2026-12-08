#!/bin/sh
# Go One, 24-select-e-os-quinze-segundos
# O prazo dos exemplos é de 150 milissegundos; no serviço, é o
# ticket.Prazo, os 15 segundos da cláusula.
set -e
cd leme
go vet .
go run .
