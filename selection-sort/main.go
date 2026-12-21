package main

import "fmt"

func selectionSort(arr []int) {
	l := len(arr)

	for i := range l {
		minIdx := i
		for j := i + 1; j < l; j++ {
			if arr[j] < arr[minIdx] {
				minIdx = j
			}
		}
		arr[i], arr[minIdx] = arr[minIdx], arr[i]
	}

	fmt.Println(arr)
}

func main() {
	arr := []int{1, 3, 4, 2, 11, 8, 7, 6, 32, 0}
	selectionSort(arr)
}
