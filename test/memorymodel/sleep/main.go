package main

import (
	"fmt"
	"time"
)

var a string

func main() {
	go func() {
		a = "hello"
	}()

	time.Sleep(time.Second)
	fmt.Println(a)
}
