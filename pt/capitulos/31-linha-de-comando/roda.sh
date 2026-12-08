#!/bin/sh
# Go One, 31-linha-de-comando
set -e
cd leme
go vet ./...
go test -count=1 -v .
EXE=./leme
[ "$(go env GOOS)" = windows ] && EXE=./leme.exe
go build -o $EXE .
printf 'QHK4B21;04:52:10;38240\r\nRTA9C03;05:17:03;41005\r\nMLP2D44;05:40:00;512\r\n' > leituras.txt
printf 'QHK4B21;04:52:10;38240\nRTA9C03;5:17:03;41.005\n\nMLP2D44;05:40:00\n' > ruins.txt
for args in "-dia 2026-04-24 leituras.txt" "" "-x 1 leituras.txt" \
	"-dia 24/04/2026 leituras.txt" "-dia 2026-04-24 nada.txt" \
	"-dia 2026-04-24 ruins.txt" "-h" "--help" \
	"leituras.txt -dia 2026-04-24"; do
	echo "== leme $args"
	codigo=0
	$EXE $args || codigo=$?
	echo "código: $codigo"
done
codigo=0
$EXE -dia 2026-04-24 ruins.txt > papel.txt 2> erros.txt || codigo=$?
echo "separado: código $codigo, papel com $(wc -l < papel.txt) linhas"
cat erros.txt
# o go run imprime o código do programa e termina, ele mesmo, com 1
codigo=0
go run . -dia 2026-04-24 nada.txt || codigo=$?
echo "go run: código $codigo"
rm -f $EXE leituras.txt ruins.txt papel.txt erros.txt
