package day4

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Position struct {
	X int
	Y int
}
type ParsedMap struct {
	FullMap map[Position]string
	Boxes   map[Position]string
	Empty   map[Position]string
	Height  int
	Width   int
}

func Run() {
	diagram := parseFile("day4.txt")
	part1(diagram)
}

func part1(diagram *ParsedMap) {
	var total int = 0

	for position := range diagram.FullMap {
		neighbors := checkAdjacent(position, diagram.Width, diagram.Height, diagram)
		fmt.Printf("  neighbor %v \n", neighbors)
		count := 0
		for _, tile := range neighbors {
			if tile == "box" {
				log.Print(tile)
				count++
			}
		}
		if count <= 4 {
			total++
		}

	}
	log.Print(total)
}
func checkAdjacent(position Position, width, height int, diagram *ParsedMap) map[Position]string {
	// direction offsets for 8 neighbors
	deltas := []struct{ dx, dy int }{
		{0, -1},  // Up
		{0, 1},   // Down
		{1, 0},   // Right
		{-1, 0},  // Left
		{1, -1},  // Upright
		{-1, -1}, // Upleft
		{1, 1},   // Downright
		{-1, 1},  // Downleft
	}

	result := make(map[Position]string, len(deltas))

	for _, d := range deltas {
		nx := position.X + d.dx
		ny := position.Y + d.dy
		if nx < 0 || nx >= width || ny < 0 || ny >= height {
			continue
		}
		neighborPos := Position{X: nx, Y: ny}
		if tile, ok := diagram.Boxes[neighborPos]; ok {
			result[neighborPos] = tile
		} else {
			result[neighborPos] = "empty"
		}
	}

	return result
}

func parseFile(filename string) *ParsedMap {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	diagram := &ParsedMap{
		FullMap: make(map[Position]string),
		Boxes:   make(map[Position]string),
		Empty:   make(map[Position]string),
		Height:  0,
	}
	var index int = 0
	for scanner.Scan() {
		line := scanner.Text()
		diagram.Width = len(line)
		for i, char := range line {
			diagram.FullMap[Position{X: i, Y: index}] = "tile"
			switch char {
			case '@':
				diagram.Boxes[Position{X: i, Y: index}] = "box"
			case '.':
				diagram.Empty[Position{X: i, Y: index}] = "empty"
			}
		}
		diagram.Height = index + 1
		index++
	}

	return diagram
}
