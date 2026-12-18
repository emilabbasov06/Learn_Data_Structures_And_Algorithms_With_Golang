package main

import "fmt"

func Identity(order int) [][]int {
	matrix := make([][]int, 0, order)

	for i := range order {
		temp := make([]int, order)
		temp[i] = 1
		matrix = append(matrix, temp)
	}

	return matrix
}

func main() {
	fmt.Println(Identity(4))
}
