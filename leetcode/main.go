package main

import (
	"fmt"
)

func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	for i := range len(strs) {
		char := strs[0][i]

		for j := 1; j < len(strs[0]); j++ {
			if i == len(strs[j]) || strs[j][i] != char {
				return strs[0][:i]
			}
		}
	}

	return strs[0]
}

func main() {
	strs := []string{"flower", "flight", "flow"}
	fmt.Println(longestCommonPrefix(strs))
}
