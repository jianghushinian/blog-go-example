package main

import (
	"fmt"
	"sync"
)

var (
	mu sync.Mutex
	a  string
)

func main() {
	mu.Lock()

	go func() {
		a = "hello, world"
		mu.Unlock()
	}()

	mu.Lock()
	fmt.Println(a)
	mu.Unlock()
}
