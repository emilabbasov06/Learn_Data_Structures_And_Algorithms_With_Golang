package main

import "fmt"

func bubbleSort(arr []int) {
	length := len(arr) - 1
	sorted := false

	for !sorted {
		sorted = true
		for i := range length {
			if arr[i+1] < arr[i] {
				temp := arr[i]
				arr[i] = arr[i+1]
				arr[i+1] = temp
				sorted = false
			}
		}
	}

	fmt.Println(arr)
}

func main() {
	arr := []int{1, 3, 4, 2, 11, 8, 7, 6, 32}
	bubbleSort(arr)
}
