package main

import "fmt"

var values = map[rune]rune{
	')': '(',
	']': '[',
	'}': '{',
}

func isValid(s string) bool {
	stack := make([]rune, 0)

	for _, char := range s {
		open, isClose := values[char]

		if !isClose {
			stack = append(stack, char)
		}

		if len(stack) == 0 {
			return false
		}

		lastOpen := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if lastOpen != open {
			return false
		}
	}

	return len(stack) == 0
	return false
}

func main() {
	fmt.Println(isValid("([)]"))
}
