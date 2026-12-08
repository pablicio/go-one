package main

import (
	"fmt"

	"leme/peso"
)

func main() {
	t, kg := peso.Toneladas(peso.Liquido(38240, 14200))
	fmt.Println(t, "t e", kg, "kg")
}
