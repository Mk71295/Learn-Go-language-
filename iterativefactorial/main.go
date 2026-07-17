package main

import "fmt"

func IterativeFactorial(n int) int {
	if n < 0 {
		return 0
	}
	result := 1
	for i := 1; i <= n; i++ {
		prev := result
		result *= i
		if result/i != prev {
			return 0
		}
	}
	return result
}
func main() {
	fmt.Println(IterativeFactorial(4))
}
