package day1

import (
	"advent_of_code/utils"
	"container/heap"
	"fmt"
	"strconv"
	"strings"
)

func generalSolution(input string, isMax bool) string {
	lines := strings.Split(input, "\n")
	counts := make(map[string]int)

	for _, id := range lines {
		currCount := counts[id]
		counts[id] = currCount + 1
	}

	ids := &IDsHeap{isMax: isMax}
	heap.Init(ids)
	for id, count := range counts {
		val, _ := strconv.Atoi(id)
		heap.Push(ids, []int{val, count})
	}

	total := 1
	for ix := 0; ix < 3; ix++ {
		total *= (*ids).data[0][0]
		heap.Pop(ids)
		fmt.Println((*ids).data[ix])
	}

	return strconv.Itoa(total)
}

func Solution(inputNum string) (string, string) {

	input := utils.GetDayInputContent(inputNum)
	return generalSolution(input, true), generalSolution(input, false)
}
