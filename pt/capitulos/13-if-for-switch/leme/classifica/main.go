package main

import "fmt"

func classifica(kg int) string {
	switch {
	case kg == 0:
		return "vazia"
	case kg < 5000:
		return "abaixo do mínimo"
	case kg <= 57000:
		return "normal"
	default:
		return "acima do limite"
	}
}

func main() {
	for _, kg := range []int{0, 512, 38240, 61000} {
		fmt.Println(kg, classifica(kg))
	}
}
