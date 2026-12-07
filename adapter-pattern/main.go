package main

import "fmt"

type Storage interface {
	Save()
}

type LegacyStorage struct {
	Data any
}

func (ls *LegacyStorage) Write() {
	fmt.Println(ls.Data.(int))
}

type Adapter struct {
	legacyS *LegacyStorage
}

func (a *Adapter) Save() {
	a.legacyS.Write()
}

func main() {
	var ls Storage = &Adapter{
		legacyS: &LegacyStorage{
			Data: 1,
		},
	}

	ls.Save()
}
