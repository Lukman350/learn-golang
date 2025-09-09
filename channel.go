package main

import (
	"fmt"
	"runtime"
)

func main() {
	runtime.GOMAXPROCS(2)

	messages := make(chan string)

	sayHello := func (to string) {
		data := fmt.Sprintf("Hello %s", to)
		messages <- data
	}

	go sayHello("John Doe")
	go sayHello("Jane Doe")
	go sayHello("Michael Jordan")

	var message1 = <-messages
	fmt.Println(message1)

	var message2 = <-messages
	fmt.Println(message2)

	var message3 = <-messages
	fmt.Println(message3)
}