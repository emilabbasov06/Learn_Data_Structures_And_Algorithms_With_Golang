package main

import (
	"fmt"
	"slices"
)

func Search(arr []int, find int) bool {
	low := 0
	high := len(arr) - 1

	for find >= arr[low] && find <= arr[high] && low <= high {
		probe := low + (high-low)*(find-arr[low])/(arr[high]-arr[low])
		fmt.Println("Probe:", probe)

		if arr[probe] == find {
			return true
		} else if arr[probe] < find {
			low = probe + 1
		} else {
			high = probe - 1
		}
	}

	return false
}

func main() {
	elements := []int{15, 48, 26, 18, 41, 86, 29, 51, 20}
	slices.Sort(elements)
	fmt.Println(Search(elements, 48))
}
