package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type idCount struct {
	id    int
	count int
}

func main() {
	entries, err := loadSortedEntries("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	if len(entries) < 3 {
		log.Fatal("fewer than 3 unique IDs round")
	}

	fmt.Println("Part 1:", part1(entries))
	fmt.Println("Part 2:", part2(entries))
}

func loadSortedEntries(filename string) ([]idCount, error) {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("invalid number %q: %v", line, err)
		}

		counts[id]++
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	entries := make([]idCount, 0, len(counts))
	for id, count := range counts {
		entries = append(entries, idCount{id: id, count: count})
	}

	slices.SortFunc(entries, func(a, b idCount) int {
		if c := cmp.Compare(b.count, a.count); c != 0 {
			return c
		}
		return cmp.Compare(b.id, a.id)
	})

	return entries, nil
}

func part1(entries []idCount) int {
	top3 := entries[:3]
	return top3[0].id * top3[1].id * top3[2].id
}

func part2(entries []idCount) int {
	bottom3 := entries[len(entries)-3:]
	return bottom3[0].id * bottom3[1].id * bottom3[2].id
}
