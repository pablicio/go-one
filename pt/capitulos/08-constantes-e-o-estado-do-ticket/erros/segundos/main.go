package main

import "fmt"

type Quilos int
type Reais int
type Segundos int

const prazo Segundos = 15

func multaDoTicket(espera Segundos) Reais {
	if espera > prazo {
		return 85
	}
	return 0
}

func main() {
	fmt.Println(14, multaDoTicket(14))
	fmt.Println(15, multaDoTicket(15))
	fmt.Println(multaDoTicket(Quilos(16)))
}
