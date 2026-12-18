package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var (
		counter atomic.Int64
		wg      sync.WaitGroup
	)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				counter.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println(counter.Load())
}
