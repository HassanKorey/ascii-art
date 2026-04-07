package main_test

import (
	main "ascii"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestLoadBanner(t *testing.T) {
	tempF, err := os.CreateTemp("", "test-*.txt")

	if err != nil {
		t.Fatalf("Error creating temp file: %v", err)
	}
	defer os.Remove(tempF.Name())

	cases := []struct {
		toWrite string
		expect  []string
	}{
		{"line1\r\nline2\r\nline3", []string{"line1", "line2", "line3"}},
		{"line4\nline5\nline6", []string{"line4", "line5", "line6"}},
		{" ", []string{" "}},
		{"", []string{""}},
	}

	for _, c := range cases {

		t.Run(c.toWrite, func(t *testing.T) {
			tempF.Truncate(0)
			tempF.Seek(0, 0)
			tempF.WriteString(c.toWrite)
			out := main.LoadBanner(strings.TrimSuffix(tempF.Name(), ".txt"))

			if !slices.Equal(c.expect, out) {
				t.Errorf("slice %v != slice %v", out, c.expect)
			}
		})
	}
}

func TestDrawAscii(t *testing.T) {
	contentLines := main.LoadBanner("standard")
	cases := []struct {
		input1        []string
		expectedLines int
	}{
		{[]string{"hello"}, 8},
		{[]string{"hello", "world"}, 16},
		{[]string{"hello", "", "world"}, 17},
		{[]string{"hello", "", "", "world"}, 18},
		{[]string{""}, 1},
		{[]string{}, 0},
	}

	for _, c := range cases {
		result := main.DrawAscii(c.input1, contentLines)
		splittedResult := strings.Split(result, "\n")

		resultLines := 0
		for _, word := range splittedResult {
			if word == "" {
				resultLines += 1
				continue
			}

			resultLines += 1
		}

		resultLines -= 1

		if resultLines != c.expectedLines {
			t.Errorf("Expected %d lines, got %d lines", c.expectedLines, resultLines)
		}
	}
}
