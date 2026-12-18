package main

import "fmt"

var a string

func main() {
	go func() {
		a = "hello"
	}()

	fmt.Println(a)
}
