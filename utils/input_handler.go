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

// Per-day layout: day<N>/input.txt. Test mode (day == "-1") reads year-root _test.txt.
func GetDayInputContent(day string) string {
	filePath := fmt.Sprintf("day%s/input.txt", day)
	if day == "-1" {
		filePath = "_test.txt"
	}
	return ReadFileContent(filePath)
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
