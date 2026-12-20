package main

import (
	"advent_of_code/2026/day2"
	"advent_of_code/2026/day1"
	"advent_of_code/utils"
	"fmt"
	"os"
)

var solutions = map[string]func(string) (string, string){
	"2": day2.Solution,
	"1": day1.Solution,
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("Please provide a day number as an argument.")
		return
	}

	day := args[0]
	solutionFunc, ok := solutions[day]
	if !ok {
		fmt.Println("Solution for day", day, "not found.")
		return
	}

	inputDay := day
	if len(args) >= 2 && args[1] == "test" {
		inputDay = utils.TestInput(day)
	}

	result1, result2 := solutionFunc(inputDay)

	fmt.Printf("Day %s results\n", day)
	fmt.Println("- Problem 1:", result1)
	fmt.Println("- Problem 2:", result2)
}
