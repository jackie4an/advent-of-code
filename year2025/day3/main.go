package main

import (
	"bytes"
	"fmt"
	"iter"
	"log"
	"os"
	"strconv"

	"aoc"
)

const (
	year = 2025
	day  = 3
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.FieldsSeq(b))
}

func solve(fields iter.Seq[[]byte]) {
	var (
		ans1 int64
		ans2 int64
	)

	for bank := range fields {
		joltage1 := findJoltage(bank, 2)
		joltage2 := findJoltage(bank, 12)
		ans1 += joltage1
		ans2 += joltage2
	}

	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}

func findJoltage(bank []byte, size int) int64 {
	n := len(bank)
	joltage := make([]byte, 0, size)
	l, r := 0, n-size

	for size > 0 && r < n && l <= r {
		idx := findMax(bank, l, r)
		joltage = append(joltage, bank[idx])
		l = idx + 1
		r++
		size--
	}

	return toInt(string(joltage))
}

func findMax(bytes []byte, from, to int) int {
	m := bytes[from]
	idx := from
	for i := from + 1; i <= to; i++ {
		if bytes[i] > m {
			idx = i
			m = bytes[i]
		}
	}
	return idx
}

func toInt(s string) int64 {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		log.Fatal(err)
	}
	return i
}
