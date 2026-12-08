# Capítulos — Go One

Uma pasta por capítulo, com os arquivos **inteiros** daquele ponto do
livro, e um `roda.sh` que executa tudo na ordem do texto:

```bash
cd capitulos/22-ler-linha-a-linha
sh roda.sh
```

Quando o capítulo mostra um erro de propósito (a recusa do compilador,
o `panic`, o teste vermelho antes do conserto, o `go vet` que aponta um
engano), a linha vem marcada com `# falha:` e o script segue em frente.
Os capítulos 0, 1 e 2 não têm programa.

Tudo aqui foi executado com o Go 1.26.11, no Windows. Algumas saídas
dependem do sistema, e o `roda.sh` avisa onde:

- as mensagens de erro de arquivo vêm no idioma e no formato do sistema;
- o arquivo aberto que não pode ser apagado (capítulo 14) e o
  executável em uso que não pode ser sobrescrito (capítulo 36) são do
  Windows; no Linux, as duas operações funcionam;
- o detector de corridas (capítulo 26) precisa de um compilador de C e
  de `CGO_ENABLED=1`;
- os tempos dos exemplos de goroutines são milissegundos de propósito:
  o prazo de verdade, 15 segundos, entra como parâmetro;
- as corridas e os empates entre goroutines dão números que mudam de
  uma execução para outra.
