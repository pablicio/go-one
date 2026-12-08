package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var feitos atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		go func() {
			wg.Add(1)
			defer wg.Done()
			feitos.Add(1)
		}()
	}
	wg.Wait()
	fmt.Println(feitos.Load())
}
