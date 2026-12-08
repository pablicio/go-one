package main

import (
	"fmt"
	"runtime"
	"time"
)

type aviso struct {
	origem string
	kg     int
}

func balanca(em time.Duration, kg int, avisos chan<- aviso) {
	time.Sleep(em)
	avisos <- aviso{"balança", kg}
}

func relogio(prazo time.Duration, avisos chan<- aviso) {
	time.Sleep(prazo)
	avisos <- aviso{origem: "relógio"}
}

func espera(balancaEm, prazo time.Duration, tamanho int) {
	avisos := make(chan aviso, tamanho)
	inicio := time.Now()
	go balanca(balancaEm, 38240, avisos)
	go relogio(prazo, avisos)
	a := <-avisos
	fmt.Printf("%s falou primeiro, com %d kg, em %v\n",
		a.origem, a.kg,
		time.Since(inicio).Round(10*time.Millisecond))
}

func main() {
	pesos := make(chan int)
	go func() { pesos <- 38240 }()
	fmt.Println(<-pesos)

	espera(40*time.Millisecond, 150*time.Millisecond, 0)
	espera(300*time.Millisecond, 150*time.Millisecond, 0)
	time.Sleep(400 * time.Millisecond)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())

	espera(40*time.Millisecond, 150*time.Millisecond, 2)
	time.Sleep(400 * time.Millisecond)
	fmt.Println("goroutines vivas:", runtime.NumGoroutine())

	c := make(chan int, 1)
	c <- 512
	fmt.Println(len(c), cap(c), <-c)
}
