package main

import (
	"bufio"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"

	"aoc"
)

const day = 1

func main() {
	f := aoc.Must(os.Open(aoc.InputPath(day)))
	defer f.Close()
	b := bufio.NewScanner(f)
	solve(b)
}

func solve(b *bufio.Scanner) {
	freq := make(map[int]int)
	for b.Scan() {
		line := b.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		freq[num]++
	}
	if err := b.Err(); err != nil {
		log.Fatal(err)
	}

	sorted := slices.Sorted(maps.Values(freq))
	n := len(sorted) - 1
	candidates1 := []int{sorted[n], sorted[n-1], sorted[n-2]}
	candidates2 := []int{sorted[0], sorted[1], sorted[2]}
	var (
		ans1 int64 = 1
		ans2 int64 = 1
	)

	for k, v := range freq {
		if slices.Contains(candidates1, v) {
			ans1 *= int64(k)
		}
		if slices.Contains(candidates2, v) {
			ans2 *= int64(k)
		}
	}

	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}
