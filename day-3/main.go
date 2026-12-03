package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Grid struct {
	cells []string
	rows  int
	cols  int
}

type Point struct {
	r, c int
}

func parseGrid(filename string) (Grid, error) {
	file, err := os.Open(filename)
	if err != nil {
		return Grid{}, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return Grid{}, err
	}

	cols := 0
	if len(lines) > 0 {
		cols = len(lines[0])
	}

	return Grid{
		cells: lines,
		rows:  len(lines),
		cols:  cols,
	}, nil
}

func (g Grid) InBounds(r, c int) bool {
	return r >= 0 && r < g.rows && c >= 0 && c < g.cols
}

func (g Grid) IsTree(r, c int) bool {
	return g.InBounds(r, c) && g.cells[r][c] == '#'
}

func (g Grid) Trees() []Point {
	var trees []Point
	for r := 0; r < g.rows; r++ {
		for c := 0; c < g.cols; c++ {
			if g.IsTree(r, c) {
				trees = append(trees, Point{r, c})
			}
		}
	}
	return trees
}

func part1(g Grid) int {
	count := 0

	for r := 0; r < g.rows; r++ {
		for c := 0; c < g.cols; c++ {
			if !g.IsTree(r, c) {
				continue
			}

			for d := 1; r+d < g.rows && c+d < g.cols; d++ {
				if g.IsTree(r, c+d) && g.IsTree(r+d, c) && g.IsTree(r+d, c+d) {
					count++
				}
			}
		}
	}

	return count
}

func part2(g Grid) int {
	trees := g.Trees()
	count := 0

	for _, p1 := range trees {
		for _, p2 := range trees {
			dr := p2.r - p1.r
			dc := p2.c - p1.c

			if dr < 0 || dc <= 0 {
				continue
			}

			p3 := Point{p2.r + dc, p2.c - dr}
			p4 := Point{p1.r + dc, p1.c - dr}

			if g.IsTree(p3.r, p3.c) && g.IsTree(p4.r, p4.c) {
				count++
			}
		}
	}

	return count
}

func main() {
	grid, err := parseGrid("input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading input: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", part1(grid))
	fmt.Println("Part 2:", part2(grid))
}
