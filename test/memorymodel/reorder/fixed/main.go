package main

import "fmt"

var a, b int

func f() {
	a = 1
	b = 2
}

func g() {
	fmt.Println(b, a)
}

func main() {
	done := make(chan struct{})

	go func() {
		f()
		close(done) // f 的写入 happens-before close
	}()

	<-done // close happens-before 这次接收
	g()
}
