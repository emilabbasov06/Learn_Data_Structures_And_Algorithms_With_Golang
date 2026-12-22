package main

import "fmt"

var vocab = map[string]int{
	"I": 1,
	"V": 5,
	"X": 10,
	"L": 50,
	"C": 100,
	"D": 500,
	"M": 1000,
}

func romanToInt(s string) int {
	total := 0
	length := len(s)

	for i := range length {
		curr := vocab[string(s[i])]
		if i+1 < length && curr < vocab[string(s[i+1])] {
			total -= curr
		} else {
			total += curr
		}
	}

	return total
}

func main() {
	fmt.Println(romanToInt("LVIII"))
}
