package main

import (
	"fmt"
	"sync"
)

func main() {
	subidas := map[string]int{}
	var wg sync.WaitGroup
	for _, placa := range []string{"QHK4B21", "RTA9C03"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100000; i++ {
				subidas[placa]++
			}
		}()
	}
	wg.Wait()
	fmt.Println(subidas)
}
