// RWMutex Basics with an Example

package main

import (
	"fmt"
	"sync"
	"time"
)

type SafeCache struct {
	mu    sync.RWMutex      // To manage concurent read and write
	cache map[string]string // Shared map to store key value paires
}

// Set addr or update a key-value pair in the cache
func (c *SafeCache) Set(key, value string) {
	c.mu.Lock()          // Exclusive write lock: no reders or writers are allowed
	defer c.mu.Unlock()  // Unblock when done, using defer for safety
	c.cache[key] = value //Write to the map
}

// Get retrives a value by key from cache
func (c *SafeCache) Get(key string) string {
	c.mu.Lock()         // Read lock allow multiple readers, blocks writers
	defer c.mu.Unlock() // Release read lock when done
	return c.cache[key]
}

func RWBasicmain() {
	// Initialing the chache with a empty map
	cache := SafeCache{cache: make(map[string]string)}
	var wg sync.WaitGroup

	//  Waitgroup to syncronize the goroutines

	// Launch one writer group
	wg.Add(1)
	go func() {
		defer wg.Done()
		cache.Set("key1", "value1")
		// set "key1" to "value1" (takes 10ms due to sleep)
		time.Sleep(10 * time.Millisecond)

		// simulate a slower write operations
	}()

	// launce 5 reeader goroutine
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Signal completion when goroutine finishes
			// Print the value of  "key1"
			fmt.Println(cache.Get("key1"))
		}()
	}
	wg.Wait()
}
