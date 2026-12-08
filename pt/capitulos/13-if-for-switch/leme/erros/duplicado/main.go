package main

import "fmt"

func main() {
	switch 2 {
	case 1, 2:
		fmt.Println("a")
	case 2:
		fmt.Println("b")
	}
}
