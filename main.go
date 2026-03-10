package main

import (
	"fmt"
	"os"
)

func main() {
	//the program expects to have exactly 2 arguments which is input and output file
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run .input.txt output.txt")
		return
	}
	inputFile := os.Args[1]
	outputFile := os.Args[2]

	//Read the entire input file
	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading file:, err")
		return
	}
	//Process the text
	result := ProcessText(string(data))

	//write the procesed text into the output file by
	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
	}
}
