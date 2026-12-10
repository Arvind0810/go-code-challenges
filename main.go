package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(fizzBuzz(15))
}

func fizzBuzz(n int) []string {
	itr := []string{}
	for i := 1; i <= n; i++ {
		if i%5 == 0 && i%3 == 0 {
			itr = append(itr, "FizzBuzz")
		} else if i%5 == 0 {
			itr = append(itr, "Buzz")
		} else if i%3 == 0 {
			itr = append(itr, "Fizz")
		} else {
			itr = append(itr, strconv.Itoa(i))
		}
	}
	return itr
}
