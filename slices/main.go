package main

import "fmt"

func twiceValue(slice []int) {
	for i, value := range slice {
		slice[i] = 2 * value
	}
}

func main() {
	slice := []int{1, 2, 3, 4, 5}
	twiceValue(slice)
	fmt.Println(slice)
}
