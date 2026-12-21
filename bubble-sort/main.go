package main

import "fmt"

func bubbleSort(arr []int) {
	length := len(arr)

	swapped := true
	for swapped {
		swapped = false
		for i := range length - 1 {
			if arr[i+1] < arr[i] {
				temp := arr[i]
				arr[i] = arr[i+1]
				arr[i+1] = temp
				swapped = true
			}
		}
	}

	fmt.Println(arr)
}

func main() {
	arr := []int{1, 3, 4, 2, 11, 8, 7, 6, 32}
	bubbleSort(arr)
}
