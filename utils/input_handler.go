package utils

import (
	"fmt"
	"os"
	"strings"
)

func ReadFileContent(path string) string {
	file, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return ""
	}

	return string(file)
}

func ReadFileLines(path string) []string {
	return strings.Split(strings.TrimSpace(ReadFileContent(path)), "\n")
}

func ReadFileLinesFormatted[T any](path string, f func(s string) T) []T {
	result := []T{}
	for _, line := range ReadFileLines(path) {
		result = append(result, f(line))
	}

	return result
}

const testSuffix = ":test"

// TestInput marks a day so GetDayInput* reads its example input instead of the real one.
func TestInput(day string) string {
	return day + testSuffix
}

// Per-day layout: day<N>/input.txt, or day<N>/test.txt when the day is marked with TestInput.
func GetDayInputContent(day string) string {
	file := "input.txt"
	if d, ok := strings.CutSuffix(day, testSuffix); ok {
		day, file = d, "test.txt"
	}
	return ReadFileContent(fmt.Sprintf("day%s/%s", day, file))
}

func GetDayInputLines(day string) []string {
	return strings.Split(strings.TrimSpace(GetDayInputContent(day)), "\n")
}

func GetDayInputLinesFormatted[T any](day string, f func(s string) T) []T {
	result := []T{}
	for _, line := range GetDayInputLines(day) {
		result = append(result, f(line))
	}

	return result
}
