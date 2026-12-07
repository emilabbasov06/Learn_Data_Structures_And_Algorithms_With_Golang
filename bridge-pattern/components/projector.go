package components

import "fmt"

type Projector struct{}

func (p *Projector) TurnOn() {
	fmt.Println("Projector is ON")
}

func (p *Projector) TurnOff() {
	fmt.Println("Projector is OFF")
}
