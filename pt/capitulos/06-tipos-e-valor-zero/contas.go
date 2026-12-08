package main

import "fmt"

func main() {
	var pequeno int8 = 127
	pequeno++
	fmt.Println(pequeno)

	a, b := 0.1, 0.2
	fmt.Println(a+b, 0.1+0.2)
	fmt.Printf("%T\n", a)

	var grande int64 = 38240
	kg := 1000
	fmt.Println(int(grande) + kg)

	kg = 38990
	fmt.Println(float64(kg)/1000, int(float64(kg)/1000))
}
