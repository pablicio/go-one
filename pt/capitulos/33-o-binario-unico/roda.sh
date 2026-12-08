#!/bin/sh
# Go One, 33-o-binario-unico
# No Windows, um binário compilado com -trimpath, numa máquina sem o
# Go, não acha a tabela de fusos; no Linux, o sistema costuma tê-la.
set -e
unset CC
export CGO_ENABLED=0
cd leme
go vet ./...
go test -count=1 .
printf 'QHK4B21;04:52:10;38240\n' > leituras.txt
go build -o leme.exe .
GOOS=windows GOARCH=386 go build -o leme-386.exe .
GOOS=linux GOARCH=amd64 go build -o leme-linux .
go build -ldflags="-s -w" -o leme-pequeno.exe .
for f in leme.exe leme-386.exe leme-linux leme-pequeno.exe; do
	echo "$f $(wc -c < $f) bytes"
done
go tool dist list | grep windows
go build -trimpath -o semtz.exe ./semtz
# falha: sem o Go na máquina, o fuso não é achado (no Windows)
env -u GOROOT ./semtz.exe || echo "(erro esperado: o capítulo mostra esta falha)"
GOOS=windows GOARCH=386 go build -trimpath \
	-ldflags "-X main.versao=2026.04.28" -o leme-casa.exe .
echo "leme-casa.exe $(wc -c < leme-casa.exe) bytes"
if [ "$(go env GOOS)" = windows ]; then
	env -u GOROOT ./leme-casa.exe -versao
	env -u GOROOT ./leme-casa.exe -dia 2026-04-28 leituras.txt
fi
go version -m leme-casa.exe | grep -E "go1|ldflags|GOARCH"
rm -f *.exe leme-linux leituras.txt
