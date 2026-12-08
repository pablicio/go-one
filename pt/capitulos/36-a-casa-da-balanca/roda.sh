#!/bin/sh
# Go One, 36-a-casa-da-balanca
# O sobrescrever recusado é do Windows; no Linux, as duas operações
# funcionam.
set -e
unset CC
export CGO_ENABLED=0
cd leme
go vet ./...
go test -count=1 -v .
GOOS=windows GOARCH=386 go build -trimpath \
	-ldflags "-X main.versao=2026.08.11" -o ../casa/leme-casa.exe .
cd ../casa
go vet ./...
go build -o servico.exe ./servico
go build -o troca.exe ./troca
go build -o confere.exe ./confere
./servico.exe &
sleep 1
codigo=0
./servico.exe || codigo=$?
echo "segunda cópia: código $codigo"
./troca.exe
wait
if [ "$(go env GOOS)" = windows ]; then
	./confere.exe
fi
rm -f *.exe leme.lock
