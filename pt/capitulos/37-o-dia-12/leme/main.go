// Comando leme: lê o arquivo de leituras da balança e escreve o
// papel do turno.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"runtime"
	"time"

	_ "time/tzdata"

	"leme/leitura"
	"leme/papel"
	"leme/turno"
)

// Códigos de saída, os mesmos do sysexits.h do Unix.
const (
	ok         = 0
	erroDeUso  = 64
	erroDados  = 65
	semEntrada = 66
	ocupada    = 75
)

// versao é trocada na compilação, com
// -ldflags "-X main.versao=...".
var versao = "dev"

func main() {
	os.Exit(roda(os.Args[1:], os.Stdout, os.Stderr))
}

func roda(args []string, saida, erros io.Writer) int {
	fl := flag.NewFlagSet("leme", flag.ContinueOnError)
	fl.SetOutput(erros)
	mostraVersao := fl.Bool("versao", false,
		"mostra a versão e sai")
	travaEm := fl.String("trava", "leme.lock",
		"arquivo que impede duas leme ao mesmo tempo")
	url := fl.String("bandeira", "",
		"endereço da API da Bandeira; vazio não envia")
	dia := fl.String("dia", "",
		"dia do turno, no formato AAAA-MM-DD")
	if err := fl.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return ok
		}
		return erroDeUso
	}
	if *mostraVersao {
		fmt.Fprintln(saida, "leme", versao, runtime.Version())
		return ok
	}
	if *dia == "" || fl.NArg() != 1 {
		fmt.Fprintln(erros, "uso: leme -dia AAAA-MM-DD arquivo")
		return erroDeUso
	}
	solta, err := trava(*travaEm)
	if err != nil {
		fmt.Fprintln(erros, "leme:", err)
		return ocupada
	}
	defer solta()
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		fmt.Fprintln(erros, "leme:", err)
		return erroDeUso
	}
	d, err := time.ParseInLocation("2006-01-02", *dia, sp)
	if err != nil {
		fmt.Fprintln(erros, "leme: dia inválido:", *dia)
		return erroDeUso
	}
	f, err := os.Open(fl.Arg(0))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintln(erros, "leme: arquivo não existe:",
				fl.Arg(0))
		} else {
			fmt.Fprintln(erros, "leme:", err)
		}
		return semEntrada
	}
	defer f.Close()
	tickets, err := leitura.Le(f, d)
	ruins := 0
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		ruins = len(j.Unwrap())
	}
	if err != nil {
		fmt.Fprintln(erros, err)
	}
	total := len(tickets) + ruins
	if total == 0 || ruins*10 > total {
		fmt.Fprintf(erros, "leme: %d de %d linhas ruins\n", ruins, total)
		return erroDados
	}
	var tu turno.Turno
	for _, tk := range tickets {
		if err := tu.Registra(tk); err != nil {
			fmt.Fprintln(erros, "leme:", err)
		}
	}
	tickets = tu.Tickets()
	if *url != "" {
		enviaTurno(*url, tickets, erros)
	}
	err = papel.Escreve(saida, d.Format("02/01/2006"), tickets)
	if err != nil {
		fmt.Fprintln(erros, "leme:", err)
		return erroDados
	}
	return ok
}
