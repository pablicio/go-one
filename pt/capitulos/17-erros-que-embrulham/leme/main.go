package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

var ErrPesoInvalido = errors.New("peso inválido")

type Recusa struct {
	Codigo int
	Motivo string
}

func (r *Recusa) Error() string {
	return fmt.Sprintf("bandeira recusou (%d): %s",
		r.Codigo, r.Motivo)
}

func valida(kg int) error {
	if kg <= 0 {
		return ErrPesoInvalido
	}
	return nil
}

func postBandeira(placa string, kg int) error {
	if kg > 57000 {
		return &Recusa{Codigo: 422, Motivo: "acima do limite"}
	}
	return nil
}

func envia(placa string, kg int) error {
	if err := valida(kg); err != nil {
		return fmt.Errorf("enviando %s: %w", placa, err)
	}
	if err := postBandeira(placa, kg); err != nil {
		return fmt.Errorf("enviando %s: %w", placa, err)
	}
	return nil
}

func enviaV(placa string, kg int) error {
	if err := valida(kg); err != nil {
		return fmt.Errorf("enviando %s: %v", placa, err)
	}
	return nil
}

func main() {
	err := envia("QHK4B21", 0)
	fmt.Println(err)
	fmt.Println(err == ErrPesoInvalido, err.Error() == "peso inválido")
	fmt.Println(errors.Is(err, ErrPesoInvalido))
	fmt.Println(errors.Unwrap(err) == ErrPesoInvalido)

	err = enviaV("QHK4B21", 0)
	fmt.Println(err, errors.Is(err, ErrPesoInvalido))

	err = envia("RTA9C03", 61000)
	fmt.Println(err)
	var r *Recusa
	if errors.As(err, &r) {
		fmt.Println("código:", r.Codigo, "motivo:", r.Motivo)
	}
	fmt.Println(errors.Is(err, ErrPesoInvalido))

	err = fmt.Errorf("turno das 4h50: %w", envia("QHK4B21", 0))
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrPesoInvalido))

	todos := errors.Join(envia("A", 0), envia("B", 61000),
		envia("C", 38240))
	fmt.Println(todos)
	fmt.Println(errors.Is(todos, ErrPesoInvalido),
		errors.As(todos, &r))

	_, err = os.Open("nao-existe.txt")
	fmt.Println(err)
	fmt.Println(errors.Is(err, fs.ErrNotExist))
	err = fmt.Errorf("abrindo o arquivo da Irene: %w", err)
	fmt.Println(errors.Is(err, fs.ErrNotExist))
	fmt.Printf("%T\n", errors.Unwrap(err))

	erros := []error{
		envia("A", 0), envia("B", 61000), todos,
		errors.New("rede fora do ar"),
	}
	inval, limite, outros := 0, 0, 0
	for _, err := range erros {
		var r *Recusa
		switch {
		case errors.Is(err, ErrPesoInvalido):
			inval++
		case errors.As(err, &r) && r.Codigo == 422:
			limite++
		default:
			outros++
		}
	}
	fmt.Println("peso inválido:", inval, "limite:", limite,
		"outros:", outros)

	fmt.Println(errors.Is(abreArquivoDaIrene("nao-existe.txt"),
		ErrSemArquivo))
	fmt.Println(abreArquivoDaIrene("nao-existe.txt"))
	fmt.Println(abreArquivoDaIrene("go.mod"))
}

var ErrSemArquivo = errors.New("arquivo da Irene não existe")

func abreArquivoDaIrene(nome string) error {
	f, err := os.Open(nome)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: %w", nome, ErrSemArquivo)
	}
	if err != nil {
		return fmt.Errorf("arquivo da Irene: %w", err)
	}
	return f.Close()
}
