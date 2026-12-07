package main

import "fmt"

type CPU struct{}

func (cpu *CPU) Start() {
	fmt.Println("CPU started.")
}

type Memory struct{}

func (memory *Memory) Initialize() {
	fmt.Println("Memory initialized.")
}

type HardDrive struct{}

func (hardDrive *HardDrive) ReadOS() {
	fmt.Println("Reading OS...")
}

type ComputerFacade struct {
	CPU *CPU
	RAM *Memory
	SSD *HardDrive
}

func (cf *ComputerFacade) StartComputer() {
	cf.CPU.Start()
	cf.RAM.Initialize()
	cf.SSD.ReadOS()
}

func main() {
	cf := &ComputerFacade{
		&CPU{},
		&Memory{},
		&HardDrive{},
	}

	cf.StartComputer()
}
