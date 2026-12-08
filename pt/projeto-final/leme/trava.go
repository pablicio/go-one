package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

// ErrOcupada é a trava já tomada por outra leme em execução.
var ErrOcupada = errors.New("outra leme já está rodando")

// trava cria o arquivo nome, que só pode existir uma vez, e
// devolve a função que o apaga. O arquivo guarda o pid de quem
// o criou, para quem precisar saber.
func trava(nome string) (func(), error) {
	f, err := os.OpenFile(nome,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		info, e := os.Stat(nome)
		if e == nil && time.Since(info.ModTime()) > 2*time.Hour {
			os.Remove(nome)
			return trava(nome)
		}
		return nil, fmt.Errorf("%w: %s existe", ErrOcupada, nome)
	}
	if err != nil {
		return nil, err
	}
	fmt.Fprintln(f, os.Getpid())
	f.Close()
	return func() { os.Remove(nome) }, nil
}
