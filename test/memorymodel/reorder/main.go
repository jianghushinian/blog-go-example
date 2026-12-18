package main

import (
	"fmt"
	"sync"
)

var a, b int

func f() {
	a = 1
	b = 2
}

func g() {
	fmt.Println(b, a)
}

func main() {
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		f()
	}()
	g()       // g 和 f 并发执行，没有同步
	wg.Wait() // 只等待 f 结束，不能给 g 建立 happens-before
}
