package main

import "fmt"

func logging() {
	fmt.Println("Selesai memanggil function")
}

func runApplication() {
	defer logging()
	fmt.Println("Run application")

	// error

	// logging() // ini ga dipanggil kalo kode diatasnya ada error (without defer)
}

func main() {
	runApplication()
}