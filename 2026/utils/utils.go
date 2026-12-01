package utils

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func ParseFile(filename string) (instructions []string) {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		instructions = append(instructions, line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return instructions
}

func StringSliceToInt(list []string) []int {
	var listInt []int
	for _, value := range list {
		valueInt, _ := strconv.Atoi(value)
		listInt = append(listInt, valueInt)
	}
	return listInt
}
