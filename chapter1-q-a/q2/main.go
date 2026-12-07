package main

import "fmt"

func Min(arr [10]int) int {
	min := arr[0]

	for i := range 10 {
		if min > arr[i] {
			min = arr[i]
		}
	}

	return min
}

func Max(arr [10]int) int {
	max := arr[0]

	for i := range 10 {
		if max < arr[i] {
			max = arr[i]
		}
	}

	return max
}

func main() {
	arr := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	fmt.Println(Min(arr))
	fmt.Println(Max(arr))

}
