package main

import (
	"fmt"
	"os"
)

func salvaTurno(nome string, linhas []string) error {
	f, err := os.Create(nome)
	if err != nil {
		return err
	}
	defer f.Close()
	for _, l := range linhas {
		if _, err := fmt.Fprintln(f, l); err != nil {
			return err
		}
	}
	return nil
}
