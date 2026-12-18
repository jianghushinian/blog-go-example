package main

import "fmt"

var (
	a    string
	done bool
)

func setup() {
	a = "hello, world"
	done = true
}

func main() {
	go setup()

	for i := 0; i < 1_000_000 && !done; i++ {
	}

	fmt.Println(a, done)
}
