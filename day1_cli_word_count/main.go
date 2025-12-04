package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		msg := "not enough arguments after program name - must be more than 1"
		fmt.Fprintf(os.Stderr, "error: %s\n", msg)
		os.Exit(1)
	}

	filename := os.Args[1]

	file, err := os.Open(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(1)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	lineCounter := 0
	wordCounter := 0
	bytesCounter := 0

	for scanner.Scan() {
		line := scanner.Text()

		bytesCounter += len(line) + 1
		lineCounter += 1

		fieldsArr := strings.Fields(line)
		wordCounter += len(fieldsArr)
	}

	if len(os.Args) > 2 {
		switch os.Args[2] {
		case "-l":
			fmt.Printf("Line count: %d", lineCounter)
		case "-w":
			fmt.Printf("Word count: %d", wordCounter)
		case "-b":
			fmt.Printf("Bytes count: %d", bytesCounter)
		default:
			fmt.Printf("not a valid arugment: %s", os.Args[2])
		}
	} else {
		fmt.Printf("wc: %d lc: %d bc: %d", wordCounter, lineCounter, bytesCounter)
	}
}
