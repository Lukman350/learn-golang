package main

import "fmt"

func Ups() any {
	return true // return type can be anything of types
}

func main() {
	var kosong any = Ups()
	fmt.Println(kosong)
}