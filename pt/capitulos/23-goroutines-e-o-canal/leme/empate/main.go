package main

import (
	"fmt"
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

func espera(balancaEm, prazo time.Duration) aviso {
	avisos := make(chan aviso, 2)
	go balanca(balancaEm, 38240, avisos)
	go relogio(prazo, avisos)
	return <-avisos
}

func main() {
	ganhou := map[string]int{}
	for i := 0; i < 20; i++ {
		a := espera(100*time.Millisecond, 100*time.Millisecond)
		ganhou[a.origem]++
	}
	fmt.Println(ganhou)
}
