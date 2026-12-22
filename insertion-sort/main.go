package main

import "fmt"

func insertionSort(arr []int) []int {
	for j := 1; j < len(arr); j++ {
		key := arr[j]
		i := j - 1
		for i > -1 && arr[i] > key {
			arr[i+1] = arr[i]
			i -= 1
		}
		arr[i+1] = key
	}

	return arr
}

func main() {
	arr := []int{1, 3, 4, 2, 11, 8, 7, 6, 32, 0}
	fmt.Println(insertionSort(arr))
}
