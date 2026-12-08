package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	campos := strings.Split("QHK4B21; 38240 ;04:52", ";")
	peso, err := strconv.Atoi(strings.TrimSpace(campos[1]))
	fmt.Println(campos[0], peso, err)
	peso, err = strconv.Atoi(campos[1])
	fmt.Println(campos[0], peso, err)
}
