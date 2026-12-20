package main

import (
	"advent_of_code/2025/day1"
	"advent_of_code/2025/day10"
	"advent_of_code/2025/day2"
	"advent_of_code/2025/day3"
	"advent_of_code/2025/day4"
	"advent_of_code/2025/day5"
	"advent_of_code/2025/day6"
	"advent_of_code/2025/day7"
	"advent_of_code/2025/day8"
	"advent_of_code/2025/day9"
	"advent_of_code/utils"
	"fmt"
	"os"
)

var solutions = map[string]func(string) (string, string){
	"10": day10.Solution,
	"9":  day9.Solution,
	"8":  day8.Solution,
	"7":  day7.Solution,
	"6":  day6.Solution,
	"5":  day5.Solution,
	"4":  day4.Solution,
	"3":  day3.Solution,
	"2":  day2.Solution,
	"1":  day1.Solution,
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
