#!/bin/sh
# Go One, 27-esperar-todos
set -e
cd leme
go vet ./todos
go run ./todos
# falha: receber do canal fechado funciona; enviar nele é panic
go run ./fechado || echo "(erro esperado: o capítulo mostra esta falha)"
# o Add dentro da goroutine conta menos que 100, e o vet aponta
go run ./erros/addtarde
go vet ./erros/addtarde || echo "(erro esperado: o capítulo mostra esta falha)"
# falha: fechar duas vezes, e fechar um canal nil
go run ./erros/fechaduas || echo "(erro esperado: o capítulo mostra esta falha)"
go run ./erros/fechanil || echo "(erro esperado: o capítulo mostra esta falha)"
