package main

import (
	"fmt"
	"sync"
)

func main() {
	pesados := 0
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pesados++
		}()
	}
	wg.Wait()
	fmt.Println(pesados)
}
