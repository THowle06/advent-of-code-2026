package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

var colorIndex = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func calculateDistance(program string) int {
	pos := colorIndex['r']
	totalDist := 0

	for _, char := range program {
		target, ok := colorIndex[char]
		if !ok {
			continue
		}

		dist := (target - pos + 6) % 6
		if dist == 0 {
			dist = 6
		}

		totalDist += dist
		pos = target
	}

	return totalDist
}

func calculateMaxDistance(program string) int {
	var counts [6]int
	remaining := 0

	for _, char := range program {
		if idx, ok := colorIndex[char]; ok {
			counts[idx]++
			remaining++
		}
	}

	pos := colorIndex['r']
	totalDist := 0

	for remaining > 0 {
		for dist := 6; dist >= 1; dist-- {
			target := (pos + dist) % 6
			if counts[target] > 0 {
				totalDist += dist
				counts[target]--
				pos = target
				remaining--
				break
			}
		}
	}

	return totalDist
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatalf("failed to read input.txt: %v", err)
	}

	program := strings.TrimSpace(string(data))
	fmt.Println("Part 1:", calculateDistance(program))
	fmt.Println("Part 2:", calculateMaxDistance(program))
}
