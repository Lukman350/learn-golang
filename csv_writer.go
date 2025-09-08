package main

import (
	"encoding/csv"
	"os"
)

func main() {
	writer := csv.NewWriter(os.Stdout)

	_ = writer.Write([]string{"name", "address", "age"})
	_ = writer.Write([]string{"John Doe", "USA", "24"})
	_ = writer.Write([]string{"Jane Doe", "Canada", "31"})

	writer.Flush()
}