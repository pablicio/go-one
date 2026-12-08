package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

type resultado struct {
	placa string
	err   error
}

func envia(placa string) error {
	time.Sleep(30 * time.Millisecond)
	if placa == "MLP2D44" {
		return fmt.Errorf("%s: bandeira recusou", placa)
	}
	return nil
}

func reenvia(
	ctx context.Context, placas []string, vagas int,
) ([]string, error) {
	res := make(chan resultado)
	vaga := make(chan struct{}, vagas)
	var wg sync.WaitGroup
	for _, p := range placas {
		wg.Go(func() {
			select {
			case vaga <- struct{}{}:
				defer func() { <-vaga }()
				res <- resultado{p, envia(p)}
			case <-ctx.Done():
				res <- resultado{p,
					fmt.Errorf("%s: %w", p, ctx.Err())}
			}
		})
	}
	go func() {
		wg.Wait()
		close(res)
	}()
	var ok []string
	var erros []error
	for r := range res {
		if r.err != nil {
			erros = append(erros, r.err)
			continue
		}
		ok = append(ok, r.placa)
	}
	slices.Sort(ok)
	return ok, errors.Join(erros...)
}

func main() {
	placas := []string{"QHK4B21", "RTA9C03", "MLP2D44",
		"BRA2E19", "KBC1A22", "PLT0000"}

	inicio := time.Now()
	var wg sync.WaitGroup
	for _, p := range placas {
		wg.Add(1)
		go func() {
			defer wg.Done()
			envia(p)
		}()
	}
	wg.Wait()
	fmt.Println("todos em",
		time.Since(inicio).Round(10*time.Millisecond))

	vaga := make(chan struct{}, 3)
	var wg4 sync.WaitGroup
	inicio = time.Now()
	for _, p := range placas {
		wg4.Go(func() {
			vaga <- struct{}{}
			defer func() { <-vaga }()
			envia(p)
		})
	}
	wg4.Wait()
	fmt.Println("seis envios em",
		time.Since(inicio).Round(10*time.Millisecond))

	inicio = time.Now()
	ok, err := reenvia(context.Background(), placas, 2)
	fmt.Println(ok)
	fmt.Println(err)
	fmt.Println("duas vagas:",
		time.Since(inicio).Round(10*time.Millisecond))

	ctx, cancel := context.WithTimeout(context.Background(),
		40*time.Millisecond)
	defer cancel()
	ok, err = reenvia(ctx, placas, 2)
	fmt.Println(len(ok), "enviadas antes de a Bandeira cair")
	fmt.Println(err)
}
