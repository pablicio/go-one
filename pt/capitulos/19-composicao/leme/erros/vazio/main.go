package main

import "fmt"

type Balanca interface {
	Le() (int, error)
}

type balancaComLog struct {
	Balanca
}

func main() {
	var b balancaComLog
	fmt.Println(b.Le())
}
