package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func startServer(ctx context.Context, name string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Duration(rand.Intn(500)) *
				time.Millisecond):
				out <- fmt.Sprintf("[%s] metric: %d", name,
					rand.Intn(100))
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(),
		2*time.Second)
	defer cancel()
	ch1 := startServer(ctx, "Alpha")
	ch2 := startServer(ctx, "Beta")
	ch3 := startServer(ctx, "Gamma")
	ch4 := FanIn(ctx, ch1, ch2, ch3)
	for val := range ch4 {
		fmt.Println(val)
	}
}

func FanIn(ctx context.Context, in ...<-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup

	for _, ch := range in {
		wg.Add(1)
		go func(c <-chan string) {
			defer wg.Done()

			select {
			case <-ctx.Done():
				return
			case val, ok := <-c:
				if !ok {
					return
				}
				out <- val
			}
		}(ch)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
