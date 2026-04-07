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
	// Takes the second argument as an input
	input := args[1]

	// Ensures an empty input stops the program and returns nothing
	if input == "" {
		return
	}

	// Replaces all <\n> character in the input with an actual newline
	input = strings.ReplaceAll(input, "\\n", "\n")

	// A condition that handles only an input of only a newline character
	if isOnlyNewLine(input) {
		for range input {
			fmt.Println()
		}
		return
	}

	// Splits input into a slice based on newline
	words := strings.Split(input, "\n")

	// grabs banner file
	contentLines := LoadBanner("standard")

	// Draws the input according the banner file style
	//  and stores it in the output variable
	output := DrawAscii(words, contentLines)
	fmt.Print(output)

}

// isOnlyNewLine function checks if the input contains only a newline or not.
func isOnlyNewLine(input string) bool {
	for _, ch := range input {
		if ch != '\n' {
			return false
		}
	}

	return true
}

// reads the banner file and gets it ready
func LoadBanner(style string) []string {
	fileName := fmt.Sprintf("%s.%s", style, "txt")

	content, err := os.ReadFile(fileName)

	if err != nil {
		fmt.Printf("Error: Error reading file %v\n", err)
		os.Exit(1)
	}

	modifiedContent := strings.ReplaceAll(string(content), "\r\n", "\n")

	contentLines := strings.Split(modifiedContent, "\n")

	return contentLines
}

// DrawAscii function draws the input according to the banner file style
func DrawAscii(words []string, contentLines []string) string {
	output := ""

	for _, word := range words {
		if word == "" {
			output += "\n"
			continue
		}
		for row := 0; row < 8; row++ {
			for _, char := range word {
				start := 1 + (int(char)-32)*9
				output += contentLines[start+row]
			}
			output += "\n"
		}

	}
	return output
}
