package main

import "fmt"

func Search(arr []int, find int) bool {
	if len(arr) == 0 {
		return false
	}

	for _, element := range arr {
		if find == element {
			return true
		}
	}

	return false
}

func main() {
	elements := []int{15, 48, 26, 18, 41, 86, 29, 51, 20}
	fmt.Println(Search(elements, 48))
}
