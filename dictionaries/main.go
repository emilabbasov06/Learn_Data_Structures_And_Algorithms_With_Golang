package main

import (
	"fmt"
	"sync"
)

type DictKey string
type DictVal string

type Dictionary struct {
	elements map[DictKey]DictVal
	lock     sync.RWMutex
}

func (dict *Dictionary) Put(key DictKey, value DictVal) {
	dict.lock.Lock()
	defer dict.lock.Unlock()

	if dict.elements == nil {
		dict.elements = make(map[DictKey]DictVal)
	}

	dict.elements[key] = value
}

func (dict *Dictionary) Contains(key DictKey) bool {
	dict.lock.RLock()
	defer dict.lock.RUnlock()

	_, exists := dict.elements[key]
	return exists
}

func (dict *Dictionary) Remove(key DictKey) bool {
	if !dict.Contains(key) {
		return false
	}

	dict.lock.Lock()
	defer dict.lock.Unlock()

	delete(dict.elements, key)
	return true
}

func (dict *Dictionary) Find(key DictKey) DictVal {
	dict.lock.RLock()
	defer dict.lock.RUnlock()
	return dict.elements[key]
}

func (dict *Dictionary) Reset() {
	dict.lock.Lock()
	defer dict.lock.Unlock()
	dict.elements = make(map[DictKey]DictVal)
}

func (dict *Dictionary) NumberOfElements() int {
	dict.lock.RLock()
	defer dict.lock.RUnlock()
	return len(dict.elements)
}

func (dict *Dictionary) GetKeys() []DictKey {
	dict.lock.RLock()
	defer dict.lock.RUnlock()

	keys := []DictKey{}

	for key := range dict.elements {
		keys = append(keys, key)
	}

	return keys
}

func (dict *Dictionary) GetValues() []DictVal {
	dict.lock.RLock()
	defer dict.lock.RUnlock()

	values := []DictVal{}
	for key := range dict.elements {
		values = append(values, dict.elements[key])
	}

	return values
}

func main() {
	dict := &Dictionary{}

	dict.Put("1", "1")
	dict.Put("2", "2")
	dict.Put("3", "3")
	dict.Put("4", "4")

	fmt.Println(dict)
}
