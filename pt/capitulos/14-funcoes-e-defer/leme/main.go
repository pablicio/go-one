package main

import (
	"fmt"
	"os"
)

func soma(pesos ...int) int {
	total := 0
	for _, kg := range pesos {
		total += kg
	}
	return total
}

func divide(kg int) (t, resto int) {
	t = kg / 1000
	resto = kg % 1000
	return
}

func contador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func escreveSemDefer(nome string, linhas []string) {
	f, _ := os.Create(nome)
	for _, l := range linhas {
		if l == "" {
			fmt.Println("linha vazia: para")
			return
		}
		fmt.Fprintln(f, l)
	}
	f.Close()
}

func escreveComDefer(nome string, linhas []string) {
	f, _ := os.Create(nome)
	defer f.Close()
	for _, l := range linhas {
		if l == "" {
			fmt.Println("linha vazia: para")
			return
		}
		fmt.Fprintln(f, l)
	}
}

func ordem() {
	defer fmt.Println("defer 1")
	defer fmt.Println("defer 2")
	fmt.Println("corpo")
}

func avaliacao() {
	kg := 38240
	defer fmt.Println("no defer:", kg)
	kg = 38360
	fmt.Println("no fim:", kg)
}

func main() {
	fmt.Println(soma(), soma(38240), soma(38240, 41005, 512))
	pesos := []int{38240, 41005}
	fmt.Println(soma(pesos...))
	t, r := divide(24040)
	fmt.Println(t, r)
	proximo := contador()
	fmt.Println(proximo(), proximo(), proximo())
	f := soma
	fmt.Printf("%T\n", f)

	linhas := []string{"QHK4B21 38240", "", "RTA9C03 41005"}
	escreveSemDefer("sem.txt", linhas)
	fmt.Println(os.Remove("sem.txt"))
	escreveComDefer("com.txt", linhas)
	fmt.Println(os.Remove("com.txt"))

	ordem()
	avaliacao()
}
