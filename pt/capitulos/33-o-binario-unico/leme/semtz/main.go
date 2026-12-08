package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		fmt.Println("semtz:", err)
		os.Exit(64)
	}
	fmt.Println("semtz: achou", sp)
}
