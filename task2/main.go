package main

import (
	"fmt"
	"sync"
)

/*
1) The main reason is data race, several goroutines increments counter at the same time so data loss and inaccuracy happens.
*/

// using sync.Mutext
func main() {
	var mu sync.Mutex
	var counter int
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}

// using atomic
//func main() {
//	var counter int64
//	var wg sync.WaitGroup
//	for i := 0; i < 1000; i++ {
//		wg.Add(1)
//		go func() {
//			defer wg.Done()
//			atomic.AddInt64(&counter, 1)
//		}()
//	}
//	wg.Wait()
//	fmt.Println(counter)
//}
