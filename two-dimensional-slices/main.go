package main

import "fmt"

func main() {
	var Array2D [8][8]int

	Array2D[3][6] = 18
	Array2D[7][4] = 3

	fmt.Println(Array2D)

	rows := 7
	cols := 9
	var Slice2D = make([][]int, rows)
	for i := range Slice2D {
		Slice2D[i] = make([]int, cols)
	}

	fmt.Println(Slice2D)
}
