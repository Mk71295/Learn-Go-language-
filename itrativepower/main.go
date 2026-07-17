package main

import "fmt"

func ItrativePower(n int, power int) int {
	if power < 0 {
		return 0
	}
	result := 1
	for i := 0; i < power; i++ {
		result *= n
	}
	return result
}


func main() {
	fmt.Println(ItrativePower(5, 3))
}
