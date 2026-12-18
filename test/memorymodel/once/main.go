package main

import (
	"fmt"
	"sync"
)

var (
	once sync.Once
	a    string
)

func setup() {
	a = "hello, world"
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			once.Do(setup)
			fmt.Println(a)
		}()
	}
	wg.Wait()
}
