package main

import (
	"fmt"
	"runtime"
	"time"
)

type Person struct {
	Name, Address string
}

func main() {
	runtime.GOMAXPROCS(2)

	messages := make(chan Person, 64)

	go func() {
		for {
			i := <-messages
			fmt.Println("receive data", i)
		}
	}()

	for i := 0; i < 100; i++ {
		person := Person{
			Name: fmt.Sprintf("John %d", i),
			Address: fmt.Sprintf("USA %d", i),
		}
		fmt.Println("send data", person)
		messages <- person
	}

	time.Sleep(1 * time.Second)
}