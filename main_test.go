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
