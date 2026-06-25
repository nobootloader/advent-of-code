package day1

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func Run() {
	start := time.Now()
	file, err := os.Open("day1/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	part1(file)
	part2(file)

	elapsed := time.Since(start)
	fmt.Println(elapsed)
}

func part1(file *os.File) {
	scanner := bufio.NewScanner(file)
	total := 0
	for scanner.Scan() {

		first := ""
		last := ""

		line := scanner.Text()
		for _, char := range line {
			if unicode.IsDigit(char) {
				if first == "" {
					first = string(char)
				}
				last = string(char)
			}
		}
		if first != "" {
			value, err := strconv.Atoi(first + last)
			if err != nil {
				log.Fatal(err)
			}
			total += value
		}
	}

	fmt.Println(total)

}

func part2(file *os.File) {
	scanner := bufio.NewScanner(file)
	total := 0
	wordToDigit := map[string]int{
		"teen":    1,
		"one":     1,
		"two":     2,
		"three":   3,
		"four":    4,
		"five":    5,
		"six":     6,
		"seven":   7,
		"eight":   8,
		"nine":    9,
		"ten":     10,
		"twenty":  20,
		"thirty":  30,
		"forty":   40,
		"fifty":   50,
		"sixty":   60,
		"seventy": 70,
		"eighty":  80,
		"ninety":  90,
	}
	for scanner.Scan() {
		numbers := ""
		line := scanner.Text()
		for _, char := range line {
			if unicode.IsDigit(char) {
				numbers += string(char)
			}
		}
		for key, val := range wordToDigit {
			if strings.Contains(line, key) {
				numbers += strconv.Itoa(val)
			}

			if strings.Contains(line, key+"teen") {
				numbers += "1" + string(val)
			}
		}
		lastIndex := len(numbers) - 1
		total += int(numbers[0] + numbers[lastIndex])

	}
	fmt.Println(total)
}
