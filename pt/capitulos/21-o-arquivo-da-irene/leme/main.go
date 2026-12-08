package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"leme/papel"
	"leme/ticket"
)

func main() {
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	dia := func(h, m int) time.Time {
		return time.Date(2026, time.April, 10, h, m, 0, 0, sp)
	}
	tickets := []ticket.Ticket{
		{Placa: "QHK4B21", Estavel: dia(4, 52), Peso: 38240},
		{Placa: "RTA9C03", Estavel: dia(5, 17), Peso: 41005},
		{Placa: "MLP2D44", Estavel: dia(5, 40), Peso: 512},
	}
	papel.Escreve(os.Stdout, "10/04/2026", tickets)

	var b strings.Builder
	papel.Escreve(&b, "10/04/2026", tickets)
	fmt.Println(len(b.String()), strings.Count(b.String(), "\n"))

	f, _ := os.Create("sem-flush.txt")
	w := bufio.NewWriter(f)
	papel.Escreve(w, "10/04/2026", tickets)
	f.Close()
	info, _ := os.Stat("sem-flush.txt")
	fmt.Println("sem Flush:", info.Size(), "bytes")

	f, _ = os.Create("com-flush.txt")
	w = bufio.NewWriter(f)
	papel.Escreve(w, "10/04/2026", tickets)
	w.Flush()
	f.Close()
	info, _ = os.Stat("com-flush.txt")
	fmt.Println("com Flush:", info.Size(), "bytes")

	os.WriteFile("direto.txt", []byte(b.String()), 0o644)
	dados, _ := os.ReadFile("direto.txt")
	fmt.Println(string(dados) == b.String())
	fmt.Println(salvaPapel("papel.txt", "10/04/2026", tickets))
	fmt.Println(salvaPapel("nao/existe/papel.txt", "x", tickets))
}

func salvaPapel(
	nome, dia string, tickets []ticket.Ticket,
) error {
	f, err := os.Create(nome)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	if err := papel.Escreve(w, dia, tickets); err != nil {
		return err
	}
	return w.Flush()
}
