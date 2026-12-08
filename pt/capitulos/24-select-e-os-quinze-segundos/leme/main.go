package main

import (
	"errors"
	"fmt"
	"time"

	"leme/ticket"
)

func mede(nome string, f func() (int, error)) {
	inicio := time.Now()
	kg, err := f()
	fmt.Printf("%-8s %5d kg %v em %v\n", nome, kg, err,
		time.Since(inicio).Round(10*time.Millisecond))
}

func main() {
	prazo := 150 * time.Millisecond
	rapida := balancaLenta{em: 40 * time.Millisecond, kg: 38240}
	lenta := balancaLenta{em: 300 * time.Millisecond, kg: 41005}

	mede("rápida", func() (int, error) { return pesoNoPrazo(rapida, prazo) })
	mede("lenta", func() (int, error) { return pesoNoPrazo(lenta, prazo) })
	mede("sleep", func() (int, error) { return pesoComSleep(rapida, prazo) })

	c := make(chan int, 1)
	select {
	case kg := <-c:
		fmt.Println("tinha:", kg)
	default:
		fmt.Println("nada no canal ainda")
	}

	a, b := make(chan string, 1), make(chan string, 1)
	conta := map[string]int{}
	for i := 0; i < 1000; i++ {
		a <- "balança"
		b <- "relógio"
		select {
		case s := <-a:
			conta[s]++
			<-b
		case s := <-b:
			conta[s]++
			<-a
		}
	}
	fmt.Println(conta)

	t := ticket.Ticket{Placa: "RTA9C03"}
	err := pesaNoPrazo(lenta, &t, prazo)
	fmt.Println(err, t.Estado, errors.Is(err, ErrPrazo))

	cancelar := make(chan struct{})
	go func() {
		time.Sleep(60 * time.Millisecond)
		close(cancelar)
	}()
	fmt.Println(pesoOuCancela(lenta, prazo, cancelar))
	fmt.Println(pesoOuCancela(rapida, prazo, nil))
	fmt.Println(pesoOuCancela(lenta, prazo, nil))
}
