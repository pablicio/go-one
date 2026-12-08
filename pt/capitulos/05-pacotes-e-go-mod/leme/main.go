package main

import (
	"fmt"

	"leme/peso"
)

func main() {
	fmt.Println(linhaDoTicket("QHK4B21", 38240))
	fmt.Println(peso.Liquido(38240, 14200))
}
