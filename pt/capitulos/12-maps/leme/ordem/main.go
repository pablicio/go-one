package main

import "fmt"

func main() {
	m := map[string]int{"QHK4B21": 38240, "RTA9C03": 41005,
		"MLP2D44": 512, "BRA2E19": 39880}
	for p := range m {
		fmt.Print(p, " ")
	}
	fmt.Println()
}
