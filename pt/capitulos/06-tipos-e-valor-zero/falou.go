package main

import "fmt"

func main() {
	peso := 0
	falou := false
	fmt.Println("antes:", peso, falou)
	peso, falou = 38240, true
	fmt.Println("depois:", peso, falou)
	peso2, falou2 := 0, true
	fmt.Println("zero de verdade:", peso2, falou2)
}
