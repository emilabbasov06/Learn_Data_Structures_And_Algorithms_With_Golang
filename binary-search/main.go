package main

import (
	"fmt"
	"slices"
)

func Search(arr []int, find int) bool {
	low, high := 0, len(arr)-1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == find {
			return true
		}

		if arr[mid] < find {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return false
}

func main() {
	elements := []int{15, 48, 26, 18, 41, 86, 29, 51, 20}
	slices.Sort(elements)

	fmt.Println(Search(elements, 48))
}
