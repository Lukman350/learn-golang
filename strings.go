package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("John Doe", "John"))
	fmt.Println(strings.Split("John Doe", " "))
	fmt.Println(strings.ToLower("jOHN dOE"))
	fmt.Println(strings.ToUpper("joHN doE"))
	fmt.Println(strings.Trim("    JOHN DOE      ", " "))
}