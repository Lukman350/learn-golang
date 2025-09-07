package main

import "fmt"

func main() {

	type NoKTP string

	var ktp NoKTP = "315812314122"
	fmt.Println(ktp)

	var contoh string = "48124812512"
	var contohKtp NoKTP = NoKTP(contoh)

	fmt.Println(contohKtp)

}