package main

import "fmt"

func numerador(prefixo string) func() string {
	n := 0
	return func() string {
		n++
		return fmt.Sprintf("%s-%04d", prefixo, n)
	}
}

func main() {
	t := numerador("T")
	n := numerador("N")
	fmt.Println(t(), t(), n(), t())
}
