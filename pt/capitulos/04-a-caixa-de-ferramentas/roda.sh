#!/bin/sh
# Go One, 04-a-caixa-de-ferramentas
set -e
gofmt -l .
# falha: o -d termina com 1 quando há diferença
gofmt -d torto.go || echo "(erro esperado: o capítulo mostra esta falha)"
go run torto.go
go run printf.go
# falha: o vet acha os três enganos do Printf
go vet printf.go || echo "(erro esperado: o capítulo mostra esta falha)"
go run largura.go
go run modelo.go
go vet modelo.go
go vet largura.go
go doc fmt.Println
go env GOOS GOARCH
