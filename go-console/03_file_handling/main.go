package main

import (
	"bufio"
	"fmt"
	"os"
)

func WriteToFile() {
	file, err := os.Create("data.txt")
	if err != nil {
		fmt.Println("Error on creating file")
		return
	}
	defer file.Close()

	file.WriteString("Hello world!\n")
	file.WriteString("Second line.\n")
	fmt.Println("File written successfully.")
}

func ReadWholeFile() {
	content, err := os.ReadFile("data.txt")
	if err != nil {
		fmt.Println("Error on reading file:", err)
		return
	}
	fmt.Println(string(content))
}

func ReadFileByLine() {
	file, err := os.Open("data.txt")
	if err != nil {
		fmt.Println("Error on opening file.")
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lineNum := 1

	for scanner.Scan() {
		fmt.Printf("Line %d: %s\n", lineNum, scanner.Text())
		lineNum++
	}
}

func main() {
	//WriteToFile()
	ReadFileByLine()
}
