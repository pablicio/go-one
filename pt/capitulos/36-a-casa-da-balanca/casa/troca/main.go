package main

import (
	"fmt"
	"os"
)

func main() {
	err := os.WriteFile("servico.exe", []byte("novo"), 0o755)
	fmt.Println("sobrescrever:", err)
	err = os.Rename("servico.exe", "servico-antigo.exe")
	fmt.Println("renomear:", err)
}
