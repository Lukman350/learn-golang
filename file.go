package main

import (
	"bufio"
	"encoding/csv"
	"io"
	"os"
	"strings"
)

func createNewFile(name string, message string) error {
	file, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY, 0666)

	if err != nil {
		return err
	}

	if file.Name()[len(file.Name())-4:] == ".csv" {
		writer := csv.NewWriter(file)
		writer.Write([]string(strings.Split(message, "\n")))
		writer.Flush()
		return nil
	}
	
	defer file.Close()
	file.WriteString(message)
	return nil
}

func readFile(name string) (string, error) {
	file, err := os.OpenFile(name, os.O_RDONLY, 0666)

	if err != nil {
		return "", err
	}

	defer file.Close()

	reader := bufio.NewReader(file)
	var message string
	for {
		line, _, err := reader.ReadLine()

		if err == io.EOF {
			break
		}

		message += string(line) + "\n"
	}

	return message, nil
}

func writeToFile(fileName string, message string) error {
	file, err := os.OpenFile(fileName, os.O_RDWR|os.O_APPEND, 0666)

	if err != nil {
		return err
	}

	defer file.Close()

	file.WriteString(message)

	return nil
}

func main() {
	// createNewFile("coba.log", "hello dude")
	// result, err := readFile("coba.log")

	// if err != nil {
	// 	fmt.Println("Error", err.Error())

	// 	return
	// }

	// fmt.Println(result)

	writeToFile("coba.log", "\ncoba edit")

	createNewFile("person.csv", "name,address,age\nJohn Doe,USA,24\nJane Doe,Canada,31")

}