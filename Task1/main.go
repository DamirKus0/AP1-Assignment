package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println(fib(3))
	fmt.Println(copyBook(7))
	fmt.Println(copyBook(0))
}
func copyBook(id int) string {
	defer trace("copyBook(" + fmt.Sprint(id) + ")")()

	fmt.Println("open source")
	defer fmt.Println("close source")

	if id <= 0 {
		return "invalid id (cleanup done)"
	}

	fmt.Println("open target")
	defer fmt.Println("close target")

	return "copied (cleanup done)"
}
func fib(n int) int {
	defer trace("fib(" + fmt.Sprint(n) + ")")()
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

var depth int

func trace(name string) func() {
	indent := strings.Repeat("  ", depth)
	fmt.Println(indent + "-> " + name)
	depth++

	return func() {
		depth--
		fmt.Println(indent + "<- " + name)
	}
	//trace(...) logs entry immediately,
	//and defer runs the returned function to log exit.
}
