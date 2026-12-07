package main

import "fmt"

func main() {
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	for i := range 2 {
		for j := range 2 {
			fmt.Println(
				matrix[i][j], matrix[i][j+1],
				matrix[i+1][j], matrix[i+1][j+1],
			)
		}
	}
}
