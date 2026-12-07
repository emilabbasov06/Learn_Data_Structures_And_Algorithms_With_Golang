package components

import "fmt"

type TV struct{}

func (tv *TV) TurnOn() {
	fmt.Println("TV is ON")
}

func (tv *TV) TurnOff() {
	fmt.Println("TV is OFF")
}
