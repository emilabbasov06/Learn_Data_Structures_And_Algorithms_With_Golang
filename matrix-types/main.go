package main

import "fmt"

func main() {
	arr := [4][5]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8, 9, 10},
		{11, 12, 13, 14, 15},
		{16, 17, 18, 19, 20},
	}

	value := arr[2][3]
	fmt.Println(value)

	// row matrix
	rowMatrix := [1][3]int{
		{1, 2, 3},
	}
	fmt.Println(rowMatrix)

	// column matrix
	columnMatrix := [4][1]int{
		{1},
		{2},
		{3},
		{4},
	}
	fmt.Println(columnMatrix)

	// lower triangular matrix
	lowerTMatrix := [3][3]int{
		{1, 0, 0},
		{1, 1, 0},
		{1, 1, 1},
	}
	fmt.Println(lowerTMatrix)

	// upper triangular matrix
	upperTMatrix := [3][3]int{
		{1, 1, 1},
		{0, 1, 1},
		{0, 0, 1},
	}
	fmt.Println(upperTMatrix)

	// null / zero matrix
	nullMatrix := [3][3]int{
		{0, 0, 0},
		{0, 0, 0},
		{0, 0, 0},
	}
	fmt.Println(nullMatrix)

}
