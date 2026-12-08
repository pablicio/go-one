package main

import "fmt"

const grande = 1 << 100

func main() {
	var x int = grande
	fmt.Println(x)
}
