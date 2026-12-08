package main

import "fmt"

const multa = 85
const prazoSegundos = 15

type Estado int

const (
	Aguardando Estado = iota
	Pesado
	Enviado
	Recusado
)

var nomes = [...]string{
	"aguardando", "pesado", "enviado", "recusado",
}

func nomeDoEstado(e Estado) string {
	return nomes[e]
}

type Quilos int
type Reais int

func main() {
	fmt.Println(multa*310, prazoSegundos)
	var m float64 = multa
	fmt.Println(m / 2)

	const grande = 1 << 100
	fmt.Println(grande >> 98)

	fmt.Println(Aguardando, Pesado, Enviado, Recusado)
	var e Estado
	fmt.Println(e, nomeDoEstado(e))
	e = Enviado
	fmt.Println(e, nomeDoEstado(e))
	fmt.Println(Enviado-Pesado, e == Enviado)

	peso := Quilos(38240)
	fmt.Println(peso + 120)
}
