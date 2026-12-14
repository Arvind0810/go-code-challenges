package main

import (
	"fmt"
	"time"
)

func sendHandSake(ch chan<- string) {
	fmt.Println("[sender] preparing payload...")
	time.Sleep(time.Millisecond * 200)

	fmt.Println("[Sender] waiting for receiver to accept...")
	ch <- "Payload ready" //block until main received

	fmt.Println("[Sender] Receiver accepted payload.")
}
func mainFunc() {
	ch := make(chan string)

	go sendHandSake(ch)

	time.Sleep(time.Millisecond * 500)
	fmt.Println("[Main] Receiving payload")
	msg := <-ch
	fmt.Println("[Main] got:", msg)
}
