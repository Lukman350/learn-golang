package main

import "fmt"

func main() {
	var names [2]string
	names[0] = "John"
	names[1] = "Doe"
	fmt.Println(names)

	for i := 0; i < len(names); i++ {
		fmt.Println(names[i])
	}

	values := [3]int{
		49,
		30,
		31,
	}
	fmt.Println(values)

	values2 := [...]int {
		481,
		12,
		154,
		152,
		1241,
	}
	fmt.Println(len(values2))
	for i := 0; i < len(values2); i++ {
		fmt.Println(values2[i])
	}
}