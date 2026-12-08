# Go One

<p align="center">
  <a href="README.md"><img src="https://img.shields.io/badge/PT-Português-009739?style=for-the-badge" alt="Português"></a>
  &nbsp;
  <a href="en/README.md"><img src="https://img.shields.io/badge/EN-English-6b7280?style=for-the-badge" alt="English"></a>
</p>

<p align="center">
  <a href="https://www.pensarbem.com.br/go-one"><img src="docs/covers/go-one.png" alt="Capa Go One" width="280"></a>
</p>


Do primeiro `go run` ao ticket que a balança já pesou. Um serviço em Go, com concorrência visível, o teste do dia 12 e o projeto **leme**.

<p align="center">
  <a href="https://www.pensarbem.com.br/go-one"><img src="https://img.shields.io/badge/Prévia-Pensar_Bem-009739?style=for-the-badge" alt="Prévia e compra"></a>
  <a href="https://www.amazon.com.br/dp/B0HSM1NJN2"><img src="https://img.shields.io/badge/Amazon-comprar-FF9900?style=for-the-badge" alt="Amazon"></a>
</p>

## Arquitetura

```mermaid
flowchart LR
  TICKET[Ticket] --> LEME[Serviço leme]
  LEME --> BAL[Balança]
```


## Rodar

O livro está em pensarbem.com.br. Aqui é o laboratório: o código da página, na ordem dos capítulos. Entre em `pt`, monte a imagem e abra um terminal.

```bash
cd pt
docker build -t livro .
docker run --rm -it -v "${PWD}:/projeto" livro bash
```

No PowerShell o volume fica `"${PWD}:/projeto"`. Quando tem `projeto-final/` (ou `projeto/`), é o sistema no último capítulo.


O código em português está em [`pt/`](pt/). `capitulos/` acompanha o livro; `projeto-final/`, quando existe, é o sistema no último capítulo.

## Com quem este livro conversa

- **[Docker One](../docker-one/)** — a imagem do serviço
- **[Linux One](../linux-one/)** — o terminal em que o `go test` roda
- **[Python One](../python-one/)** — outro jeito de expor um serviço HTTP

## Licença

O código é MIT (Thiago Nogueira / Editora Pensar Bem). O texto, as capas e as artes dos livros são da editora.

— [Editora Pensar Bem](https://www.pensarbem.com.br) · [catálogo de tecnologia](https://www.pensarbem.com.br/tecnologia)
