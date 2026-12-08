package main

import (
	"errors"
	"fmt"
	"strconv"
)

func pesoDoTexto(s string) (int, error) {
	kg, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if kg <= 0 {
		return 0, errors.New("peso não positivo")
	}
	return kg, nil
}

func main() {
	for _, s := range []string{"38240", "0", "38.240"} {
		fmt.Println(pesoDoTexto(s))
	}
}
