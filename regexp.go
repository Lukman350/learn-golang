package main

import (
	"fmt"
	"regexp"
)

func main() {
	regex := regexp.MustCompile(`lu([a-z])`)

	fmt.Println(regex.MatchString("lukman"))
	fmt.Println(regex.MatchString("lucky"))
	fmt.Println(regex.MatchString("luKMAN"))
	fmt.Println(regex.MatchString("john"))

	fmt.Println(regex.FindAllString("lukman lucky luKMAN john", 10))
}