package main

import (
	"fmt"
	"sync"
)

type contagem struct {
	mu      sync.Mutex
	subidas map[string]int
}

func (c *contagem) soma(placa string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.subidas[placa]++
}

func main() {
	c := &contagem{subidas: map[string]int{}}
	var wg sync.WaitGroup
	for _, placa := range []string{"QHK4B21", "RTA9C03"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100000; i++ {
				c.soma(placa)
			}
		}()
	}
	wg.Wait()
	fmt.Println(c.subidas)
}
