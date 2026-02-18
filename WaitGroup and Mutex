package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	funcwithWaitGroup()
}
func funcwithWaitGroup() {
	start := time.Now()
	var score int
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Nanosecond)
			mu.Lock()
			score++
			mu.Unlock()
		}()
	}
	wg.Wait()

	fmt.Println(score)
	fmt.Println(time.Now().Sub(start).Seconds())
}
