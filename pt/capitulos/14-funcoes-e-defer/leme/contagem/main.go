package main

import "fmt"

func gravaErrado(entrada []string) {
	linhas := 0
	defer fmt.Println("errado: terminou com", linhas, "linhas")
	for range entrada {
		linhas++
	}
}

func gravaCerto(entrada []string) {
	linhas := 0
	defer func() {
		fmt.Println("certo: terminou com", linhas, "linhas")
	}()
	for range entrada {
		linhas++
	}
}

func main() {
	e := []string{"QHK4B21 38240", "RTA9C03 41005"}
	gravaErrado(e)
	gravaCerto(e)
}
