package main

import "fmt"

func registra(turno []int, kg int) {
	turno = append(turno, kg)
	fmt.Println("dentro:", len(turno))
}

func registraCerto(turno []int, kg int) []int {
	return append(turno, kg)
}

func main() {
	var turno []int
	registra(turno, 38240)
	fmt.Println("fora:", len(turno))
	turno = registraCerto(turno, 38240)
	fmt.Println("fora:", len(turno))
}
