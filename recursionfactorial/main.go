package main

import "fmt"

func RecursionFactorial(n int) int {
	if n < 0 || n > 20 {
		return 0
	}
	if n == 0 {
		return 1
	}
	return n*RecursionFactorial(n - 1)
}
func main() {
	fmt.Println(RecursionFactorial(4))
}
