package main

import "fmt"

func main() {
	var nilai32 int32 = 32768 // max: 2147483647
	var nilai64 int64 = int64(nilai32) // max: 922337203685477807
	var nilai16 int16 = int16(nilai32) // max: 32767 (jadi mundur kebelakang/overflow)

	fmt.Println(nilai32)
	fmt.Println(nilai64)
	fmt.Println(nilai16)

	var name = "John Doe"
	var j byte = name[0]
	var jString string = string(j)

	fmt.Println(j, jString)
}