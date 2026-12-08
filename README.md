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
  [![Prévia e compra](https://img.shields.io/badge/Pensar_Bem-prévia_e_compra-009739?style=for-the-badge)](https://www.pensarbem.com.br/go-one)
  [![Amazon](https://img.shields.io/badge/Amazon-comprar-FF9900?style=for-the-badge)](https://www.amazon.com.br/dp/B0HSM1NJN2)
</p>

## Arquitetura

```mermaid
flowchart LR
  TICKET[Ticket] --> LEME[Serviço leme]
  LEME --> BAL[Balança]
```


## Como acompanhar o livro

O e-book ensina; esta pasta deixa o programa rodando. Entre em `pt`, construa a imagem e abra um terminal nela. Cada capítulo do livro tem uma pasta de exemplos — a versão do arquivo **naquele ponto da história**, não a versão final.

```bash
cd pt
docker build -t livro .
docker run --rm -it -v "${PWD}:/projeto" livro bash
```

No PowerShell o volume é `"${PWD}:/projeto"`. O projeto final, quando existe, é o sistema inteiro no estado do último capítulo — útil para ver o desenho completo depois de ter construído as peças.


O código em português está em [`pt/`](pt/). `capitulos/` acompanha o livro; `projeto-final/`, quando existe, é o sistema no último capítulo.

## Com quem este livro conversa

- **[Docker One](../docker-one/)** — a imagem do serviço
- **[Linux One](../linux-one/)** — o terminal em que o `go test` roda
- **[Python One](../python-one/)** — outro jeito de expor um serviço HTTP

## Licença

O código é MIT (Thiago Nogueira / Editora Pensar Bem). O texto, as capas e as artes dos livros são da editora.

— [Editora Pensar Bem](https://www.pensarbem.com.br) · [catálogo de tecnologia](https://www.pensarbem.com.br/tecnologia)
