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

	if input == "" {
		return
	}

	input = strings.ReplaceAll(input, "\\n", "\n")
	if isOnlyNewLine(input) {
		for range input {
			fmt.Println()
		}
		return
	}

	words := strings.Split(input, "\n")

	contentLines := LoadBanner("standard")

	output := DrawAscii(words, contentLines)
	fmt.Print(output)

}

func isOnlyNewLine(input string) bool {
	for _, ch := range input {
		if ch != '\n' {
			return false
		}
	}

	return true
}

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
