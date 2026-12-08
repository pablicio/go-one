package main

import "fmt"

func main() {
	peso, falou := 0, false
	if falou {
		fmt.Println("pode sair:", peso, "kg")
	} else {
		fmt.Println("aguardando a balança")
	}
	peso, falou = 38240, true
	if falou {
		fmt.Println("pode sair:", peso, "kg")
	} else {
		fmt.Println("aguardando a balança")
	}
	peso, falou = 0, true
	if falou {
		fmt.Println("pode sair:", peso, "kg")
	} else {
		fmt.Println("aguardando a balança")
	}
}
