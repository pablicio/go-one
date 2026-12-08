# Projeto final — a leme do dia 12

O comando que lê o arquivo de leituras da balança, recusa a repesagem,
manda os tickets à Bandeira e escreve o papel da Irene. Só biblioteca
padrão do Go; o `go.mod` não tem nenhum `require`.

```bash
cd leme
go test ./...
go run . -dia 2026-08-12 leituras.txt
go run . -dia 2026-08-12 -bandeira https://... leituras.txt
```

| Pacote | Capítulos |
| --- | --- |
| `ticket` | structs, ponteiros, constantes, JSON, logs, idempotência |
| `leitura` | ler linha a linha |
| `turno` | testes, o mapa e a corrida, o peso que entrou duas vezes |
| `bandeira` | JSON do ticket, o cliente da Bandeira |
| `envio` | o context cancelado |
| `papel` | o arquivo da Irene |
| `main` | linha de comando, binário único, a casa da balança |

Códigos de saída: 0 sucesso, 64 uso errado, 65 dados ruins, 66 arquivo
de entrada ausente, 75 outra leme rodando.

O binário da casa da balança, Windows de 32 bits:

```bash
CGO_ENABLED=0 GOOS=windows GOARCH=386 go build -trimpath \
	-ldflags "-X main.versao=2026.08.11" -o leme-casa.exe .
```

O `roda.sh` faz tudo isso em ordem, incluindo o `TestDia12`, a manhã do
dia 12 em miniatura. Testado com o Go 1.26.11; compila também na 1.27,
pela promessa de compatibilidade.
