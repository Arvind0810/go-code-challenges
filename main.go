package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	var count int
	var wg sync.WaitGroup

	for i := 0; i <= 1000; i++ {
		wg.Add(1)
		go func() {
			defer func() {
				wg.Done()
				mu.Unlock()
			}()
			mu.Lock()
			count++
		}()
	}
	wg.Wait()
	fmt.Println(count)
}
