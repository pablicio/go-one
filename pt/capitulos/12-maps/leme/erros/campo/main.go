package main

import "leme/ticket"

func main() {
	m := map[string]ticket.Ticket{"QHK4B21": {Peso: 38240}}
	m["QHK4B21"].Peso = 38360
}
