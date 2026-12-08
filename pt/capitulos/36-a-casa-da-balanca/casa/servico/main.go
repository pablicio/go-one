package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

func trava(nome string) (func(), error) {
	f, err := os.OpenFile(nome,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return nil, fmt.Errorf(
			"outra leme já está rodando (%s existe)", nome)
	}
	if err != nil {
		return nil, err
	}
	fmt.Fprintln(f, os.Getpid())
	f.Close()
	return func() { os.Remove(nome) }, nil
}

func main() {
	solta, err := trava("leme.lock")
	if err != nil {
		fmt.Fprintln(os.Stderr, "leme:", err)
		os.Exit(75)
	}
	defer solta()
	fmt.Println("serviço no ar, pid", os.Getpid())
	time.Sleep(2 * time.Second)
	fmt.Println("serviço saiu")
}
