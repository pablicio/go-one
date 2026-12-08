package main

import (
	"fmt"
	"maps"
	"slices"

	"leme/ticket"
)

func main() {
	porPlaca := map[string]ticket.Ticket{
		"QHK4B21": {Placa: "QHK4B21", Peso: 38240, Falou: true},
		"RTA9C03": {Placa: "RTA9C03", Peso: 41005, Falou: true},
	}
	fmt.Println(len(porPlaca), porPlaca["QHK4B21"].Peso)

	t := porPlaca["ZZZ0000"]
	fmt.Printf("%+v\n", t)

	t, ok := porPlaca["ZZZ0000"]
	fmt.Println(ok)
	t, ok = porPlaca["RTA9C03"]
	fmt.Println(t.Peso, ok)

	porPlaca["MLP2D44"] = ticket.Ticket{
		Placa: "MLP2D44", Peso: 512}
	delete(porPlaca, "RTA9C03")
	delete(porPlaca, "NAOEXISTE")
	fmt.Println(len(porPlaca))

	x := porPlaca["QHK4B21"]
	x.Peso = 38360
	porPlaca["QHK4B21"] = x
	fmt.Println(porPlaca["QHK4B21"].Peso)

	subidas := map[string]int{}
	placas := []string{"QHK4B21", "RTA9C03", "QHK4B21"}
	for _, p := range placas {
		subidas[p]++
	}
	fmt.Println(subidas)

	for _, p := range slices.Sorted(maps.Keys(subidas)) {
		fmt.Println(p, subidas[p])
	}

	var vazio map[string]int
	fmt.Println(len(vazio), vazio["x"], vazio == nil)
}
