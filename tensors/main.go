package main

import (
	"fmt"
	"math/rand"
)

func main() {
	arr := [3][3][3]int{}

	for i := range 3 {
		for j := range 3 {
			for k := range 3 {
				arr[i][j][k] = rand.Intn(3)
			}
		}
	}

	for j := range 3 {
		for k := range 3 {
			fmt.Printf("%d ", arr[0][j][k])
		}
		fmt.Printf("\n")
	}

	fmt.Println("######")

	for j := range 3 {
		for k := range 3 {
			fmt.Printf("%d ", arr[1][j][k])
		}
		fmt.Printf("\n")
	}

	fmt.Println("######")

	for j := range 3 {
		for k := range 3 {
			fmt.Printf("%d ", arr[2][j][k])
		}
		fmt.Printf("\n")
	}

}
