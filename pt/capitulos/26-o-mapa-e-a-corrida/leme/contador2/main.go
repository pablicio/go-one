package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	pesados := 0
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			pesados++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(pesados)
}
