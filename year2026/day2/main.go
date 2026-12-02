package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"

	"aoc"
)

const (
	year = 2026
	day  = 2
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	fmt.Println("part1:", part1(b))
	fmt.Println("part2:", part2(b))
}

func part1(program []byte) int {
	waypoints := []byte{'r', 'o', 'y', 'g', 'b', 'v'}
	n, i, ans := len(waypoints), 0, 0
	for _, next := range program {
		j := slices.Index(waypoints, next)
		if j == -1 {
			continue
		}
		if j <= i {
			j += n
		}
		ans += j - i
		i = j % n
	}
	return ans
}

func part2(program []byte) int {
	order := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	slices.SortFunc(program, func(a, b byte) int {
		return cmp.Compare(slices.Index(order, a), slices.Index(order, b))
	})
	return part1(program)
}
