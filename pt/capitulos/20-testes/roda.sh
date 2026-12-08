#!/bin/sh
# Go One, 20-testes
set -e
cd vermelho
# falha: o teste do registro repetido, antes do conserto
go test ./turno || echo "(erro esperado: o capítulo mostra esta falha)"
cd ../leme
go vet ./...
go test -count=1 -v ./turno
go test -count=1 -cover ./...
go test -count=1 -run 'TestRegistra/mesmo' -v ./turno
