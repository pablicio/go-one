package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	f, _ := os.Create("papel.txt")
	w := bufio.NewWriter(f)
	defer f.Close()
	defer w.Flush()
	fmt.Fprintln(w, "04:52  QHK4B21    38240 kg")
	log.Fatal("bandeira fora do ar")
}
