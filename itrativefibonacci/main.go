package main

import "fmt"

func ItrativeFibonacci(index int) int {
	if index < 0 {
		return -1
	}
	if index == 0 {
		return 0
	}
	if index == 1 {
		return 1
	}
	a := 0
	b := 1
	for i := 2; i <= index; i++ {
		new := a + b
		a = b
		b = new
	}
	return b
}
func main() {
	fmt.Println(ItrativeFibonacci(4))
}
