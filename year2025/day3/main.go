package main

import (
	"bytes"
	"fmt"
	"iter"
	"os"

	"aoc"
)

const (
	year = 2025
	day  = 3
)

var t = []byte(`987654321111111
811111111111119
234234234234278
818181911112111`)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.FieldsSeq(b))
}

func solve(fields iter.Seq[[]byte]) {
	var ans1 int
	for bank := range fields {
		l, n := 0, len(bank)
		m := -1
		for l < n-1 {
			for l < n-2 && bank[l+1] >= bank[l] {
				l++
			}
			r := findMax(bank, l+1)
			next := toInt(bank[l])*10 + toInt(bank[r])
			m = max(m, next)
			l++
		}
		ans1 += m
	}
	fmt.Printf("part1: %d\n", ans1)
}

func findMax(bytes []byte, from int) int {
	m := bytes[from]
	idx := from
	for i := from + 1; i < len(bytes); i++ {
		if bytes[i] > m {
			idx = i
			m = bytes[i]
		}
	}
	return idx
}

func toInt(b byte) int {
	return int(b - '0')
}
