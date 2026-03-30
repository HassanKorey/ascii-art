package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	args := os.Args
	// Ensures that it takes only 2 arguments
	if len(args) != 2 {

		fmt.Println("Usage: go run . <text-to-draw>")
		return
	}

	input := args[1]

	if input == ""{
		return
	}
	content, err := os.ReadFile("thinkertoy.txt")

	if err != nil {
		fmt.Println("Error reading file!")
	}

	input = strings.ReplaceAll(input, "\\n", "\n")
	
	modifiedContent := strings.ReplaceAll(string(content), "\r\n", "\n")
 
	contentLines := strings.Split(string(modifiedContent), "\n")

	words := strings.Split(input, "\n")

	for _, word := range words {
		if word == "" {
			fmt.Print()
			continue
		}
		for row := 0; row < 8; row++ {
			for _, char := range word {
				start := (int(char) - 32) * 9
				fmt.Print(contentLines[start+row])
			}
			fmt.Println()
		}
		
	}

}
