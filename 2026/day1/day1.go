package day1

import (
	"aoc2026/utils"
	"cmp"
	"fmt"
	"slices"
)

func Run() {
	list := utils.ParseFile("/Users/nobootloader/coding/advent-of-code/2026/day1/day1.txt")
	part1(list)
	part2(list)
}

type ID struct {
	Key   int
	Count int
}

func part1(list []string) {
	var top3 []int
	intList := utils.StringSliceToInt(list)
	IDMap := countOccurrence(intList)
	SortedIDs := processMap(IDMap)

	for j := 0; j < min(3, len(SortedIDs)); j++ {
		top3 = append(top3, SortedIDs[j].Key)
	}
	total := 1
	for _, num := range top3 {
		total *= num
	}
	fmt.Println("part 1: ", total)
}

func part2(list []string) {
	var top3 []int
	intList := utils.StringSliceToInt(list)
	IDMap := countOccurrence(intList)
	SortedIDs := processMap(IDMap)

	slices.Reverse(SortedIDs)

	for j := 0; j < min(3, len(SortedIDs)); j++ {
		top3 = append(top3, SortedIDs[j].Key)
	}
	total := 1
	for _, num := range top3 {
		total *= num
	}
	fmt.Println("part 2: ", total)
}

func countOccurrence(list []int) map[int]int {
	IDCount := make(map[int]int)
	for _, value := range list {
		IDCount[value]++
	}
	return IDCount
}

func processMap(IdMap map[int]int) []ID {
	var IDs []ID

	for key, value := range IdMap {
		IDs = append(IDs, ID{key, value})
	}

	slices.SortFunc(IDs, func(a, b ID) int {
		return cmp.Compare(b.Count, a.Count)
	})

	return IDs
}
