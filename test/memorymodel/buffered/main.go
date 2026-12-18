package main

import (
	"fmt"
	"sync"
)

var limit = make(chan int, 3)

func main() {
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			limit <- 1
			fmt.Println(i)
			<-limit
		}(i)
	}
	wg.Wait()
}
