package main

import (
	"fmt"
	"time"
)

func esperaAte(d time.Duration) { fmt.Println(d) }

func main() {
	const prazo = 15
	esperaAte(prazo)
	esperaAte(15 * time.Second)
}
