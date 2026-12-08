package main

import (
	"log"
	"os"
)

func main() {
	log.Println("erro")
	log.Printf("enviado %s %d", "QHK4B21", 38240)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.SetPrefix("leme ")
	log.Println("com microssegundos e prefixo")
	l := log.New(os.Stdout, "", 0)
	l.Println("sem data, na saída padrão")
}
