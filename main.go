package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("[Worker %d] started: %s\n", id, job)
		time.Sleep(150 * time.Millisecond)
		fmt.Printf("[Worker %d] completed: %s\n", id, job)
	}
}
func main() {
	jobs := make(chan string) // unbuffered: blocked until a worker receives
	var wg sync.WaitGroup

	wg.Add(1)
	go worker(1, jobs, &wg)

	tasks := []string{"invoice-101", "invoice-102", "invoice-103"}
	for _, task := range tasks {
		fmt.Printf("[Main] Handing off %s...\n", task)
		jobs <- task // wait until a worker pull a task
		fmt.Printf("[Main] %s accepted\n", task)
	}

	close(jobs)
	wg.Wait()
	fmt.Println("All task processed")
}
