package main

import "fmt"

func main() {
	pesos := make(chan int)
	kg := <-pesos
	fmt.Println(kg)
}
