package main

import (
	"flag"
	"fmt"
)

func main() {
	hostname := flag.String("hostname", "localhost", "Database hostname")
	username := flag.String("username", "root", "Database username")
	password := flag.String("password", "root", "Database password")
	port := flag.Int("port", 3306, "Database port")

	flag.Parse()

	fmt.Println("username", *username)
	fmt.Println("password", *password)
	fmt.Println("hostname", *hostname)
	fmt.Println("port", *port)
}