package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func worker(ctx context.Context, id int, jobs <-chan int, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			time.Sleep(time.Millisecond * 100) // wait from 100 millisecond
			select {
			case results <- fmt.Sprintf("worker-%d processed job %d", id, job):
				return
			case <-ctx.Done():
				return

			}
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	jobs := make(chan int, 5)
	results := make(chan string, 5)
	var wg sync.WaitGroup

	// fan-out starts with 3 concurent worker
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go worker(ctx, w, jobs, results, &wg)
	}
	// sending values to the chanel
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)
	// close results once all worker finis
	go func() {
		wg.Wait()
		close(results)
	}()

	// fan-in: collects results as they arrives
	for res := range results {
		fmt.Println(res)
	}
}
