package main

import (
	"fmt"
	"sync"
)

var (
	a    string
	done bool
	once sync.Once
)

func setup() {
	a = "hello, world"
	done = true
}

func doprint() {
	if !done {
		once.Do(setup)
	}
	fmt.Println(a)
}

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			doprint()
		}()
	}
	wg.Wait()
}
