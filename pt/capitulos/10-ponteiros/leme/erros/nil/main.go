package main

import (
	"fmt"

	"leme/ticket"
)

func main() {
	var vazio *ticket.Ticket
	fmt.Println(vazio == nil)
	fmt.Println(vazio.Peso)
}
