package main

import (
	"fmt"
)

func computeSquares(n int, out chan<- int) {
	out <- n * n
}
func main() {
	ch := make(chan int)
	go computeSquares(9, ch)
	result := <-ch
	fmt.Println("square:", result)
}
