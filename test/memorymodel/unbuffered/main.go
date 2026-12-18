package main

import "fmt"

var a string

func main() {
	ch := make(chan struct{})

	go func() {
		a = "hello, world"
		<-ch
	}()

	ch <- struct{}{}
	fmt.Println(a)
}
