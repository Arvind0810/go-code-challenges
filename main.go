package main

import (
	"fmt"
	"sync"
	"time"
)

func fetchItem(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(time.Millisecond * 100)
	fmt.Printf("Finished item %d\n", id)
}
func main() {
	var wg sync.WaitGroup

	for i := 1; i < 5; i++ {
		wg.Add(1)
		go fetchItem(i, &wg)
	}

	wg.Wait()
	fmt.Println("All items completed!")
}
