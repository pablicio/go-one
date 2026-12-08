package main

import "fmt"

func main() {
	horas := []string{"04:31", "4:31", "04:52"}
	for _, h := range horas {
		fmt.Println(h, h >= "04:50")
	}
}
