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

	intList := utils.StringSliceToInt(list)
	IDMap := countOccurrence(intList)
	threeMostCommon := processMap(IDMap, "ascending")

	fmt.Println("part 1: ", threeMostCommon)
}

func part2(list []string) {

	intList := utils.StringSliceToInt(list)
	IDMap := countOccurrence(intList)
	threeLeastCommon := processMap(IDMap, "descending")

	fmt.Println("part 2: ", threeLeastCommon)
}

func countOccurrence(list []int) map[int]int {
	IDCount := make(map[int]int)
	for _, value := range list {
		IDCount[value]++
	}
	return IDCount
}

func processMap(IdMap map[int]int, direction string) int {
	var IDs []ID
	var top3 []int
	for key, value := range IdMap {
		IDs = append(IDs, ID{key, value})
	}
	if direction == "ascending" {
		slices.SortFunc(IDs, func(a, b ID) int {
			return cmp.Compare(b.Count, a.Count)
		})
	}
	if direction == "descending" {
		slices.SortFunc(IDs, func(a, b ID) int {
			return cmp.Compare(a.Count, b.Count)
		})
	}

	for j := 0; j < min(3, len(IDs)); j++ {
		top3 = append(top3, IDs[j].Key)
	}

	total := 1
	for _, num := range top3 {
		total *= num
	}

	return total
}
