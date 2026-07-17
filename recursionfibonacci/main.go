package main

import "fmt"

func RecursionFibonacci(index int) int {
	if index < 0 {
		return -1
	}
	if index == 0 {
		return 0
	}
	if index ==1{
		return 1
	}
	return RecursionFibonacci(index-1) + RecursionFibonacci(index-2)
}
func main() {
	fmt.Println(RecursionFibonacci(4))
}
