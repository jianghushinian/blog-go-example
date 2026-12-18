package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	var (
		m      sync.Map
		stores atomic.Int64
		wg     sync.WaitGroup
	)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, ok := m.Load("key"); !ok {
				time.Sleep(10 * time.Millisecond)
				m.Store("key", i)
				stores.Add(1)
			}
		}(i)
	}
	wg.Wait()

	v, _ := m.Load("key")
	fmt.Println("stores:", stores.Load(), "value:", v)
}
