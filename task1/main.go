package main

import (
	"fmt"
	"sync"
)

// using sync.Map
//func main() {
//	var m sync.Map
//	for i := 0; i < 100; i++ {
//		go func(key int) {
//			m.Store("key", key)
//		}(i)
//	}
//	value, ok := m.Load("key")
//	if !ok {
//		fmt.Println(ok)
//	}
//	fmt.Printf("Value: %d\n", value)
//}

// using sync.RWMutex
func main() {
	var mu sync.RWMutex
	unsafeMap := make(map[string]int)

	for i := 0; i < 100; i++ {
		go func(key int) {
			mu.Lock()
			unsafeMap["key"] = key
			mu.Unlock()
		}(i)
	}

	mu.RLock()
	value := unsafeMap["key"]
	mu.RUnlock()
	fmt.Printf("Value: %d\n", value)
}
