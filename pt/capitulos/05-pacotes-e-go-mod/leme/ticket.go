package main

import "fmt"

func linhaDoTicket(placa string, peso int) string {
	return fmt.Sprintf("%s %d kg", placa, peso)
}
