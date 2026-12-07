package main

import "fmt"

func FindFibonacci(n int) int {
	if n <= 1 {
		return n
	}

	return FindFibonacci(n-1) + FindFibonacci(n-2)
}

func main() {
	fmt.Println(FindFibonacci(5))
}
