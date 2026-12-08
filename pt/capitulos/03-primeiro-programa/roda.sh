#!/bin/sh
# Go One, 03-primeiro-programa
set -e
go run peso.go
go run linha.go
go run liquido.go
# falha: variável declarada e não usada
go run erros/sem-uso.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: pacote importado e não usado
go run erros/importa-os.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: pacote usado e não importado
go run erros/sem-import.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: a chave na linha de baixo
go run erros/chave.go || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: Println com p minúsculo
go run erros/minuscula.go || echo "(erro esperado: o capítulo mostra esta falha)"
