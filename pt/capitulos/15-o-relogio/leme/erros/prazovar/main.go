package main

import (
	"fmt"
	"time"
)

func esperaAte(d time.Duration) { fmt.Println(d) }

func main() {
	var prazo = 15
	esperaAte(prazo)
}
