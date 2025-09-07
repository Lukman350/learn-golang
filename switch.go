package main

import "fmt"

func main() {
	name := "루크만"

	switch name {
	case "John":
		fmt.Println("Hello John")
	case "Jane":
		fmt.Println("Hello Jane")
	case "루크만":
		fmt.Println("안녕하세요, 루크만")
	default:
		fmt.Println("안녕하세요, 이름이 뭐예요?")
	}

	// short statement
	switch length := len(name); length > 10 {
	case true:
		fmt.Println("Your name is too long")
	case false:
		fmt.Println("Your name is correct")
	}
}