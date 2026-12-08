package main

import (
	"fmt"

	"dois/peso"
)

func main() {
	fmt.Println(linhaDoTicket("QHK4B21", 38240))
	fmt.Println(peso.Liquido(38240, 14200))
}
