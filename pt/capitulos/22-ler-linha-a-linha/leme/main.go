package main

import (
	"fmt"
	"os"
	"time"

	"leme/leitura"
	"leme/papel"
)

func leTurno(nome string, dia time.Time) error {
	f, err := os.Open(nome)
	if err != nil {
		return err
	}
	defer f.Close()
	tickets, err := leitura.Le(f, dia)
	ruins := 0
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		ruins = len(j.Unwrap())
	}
	papel.Escreve(os.Stdout, "13/04/2026", tickets)
	if err != nil {
		fmt.Println("linhas recusadas:")
		fmt.Println(err)
	}
	total := len(tickets) + ruins
	if total > 0 && ruins*10 > total {
		return fmt.Errorf("%d de %d linhas ruins: arquivo recusado",
			ruins, total)
	}
	return nil
}

func main() {
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	dia := time.Date(2026, time.April, 13, 0, 0, 0, 0, sp)
	fmt.Println(leTurno("leituras.txt", dia))
	fmt.Println(leTurno("leituras-ruins.txt", dia))
}
