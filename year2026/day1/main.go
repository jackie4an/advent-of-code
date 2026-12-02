package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"aoc"
)

const (
	year = 2026
	day  = 1
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(strings.Fields(string(b)))
}

func solve(fields []string) {
	freq := make(map[int]int)
	for _, line := range fields {
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		freq[num]++
	}

	sorted := slices.SortedFunc(maps.Keys(freq), func(a, b int) int {
		return cmp.Compare(freq[a], freq[b])
	})
	n := len(sorted) - 1
	var (
		ans1 int64 = int64(sorted[n]) * int64(sorted[n-1]) * int64(sorted[n-2])
		ans2 int64 = int64(sorted[0]) * int64(sorted[1]) * int64(sorted[2])
	)

	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}
