package main

import (
	"fmt"
	"iter"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode"

	"aoc"
)

const (
	year = 2025
	day  = 2
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	it := strings.FieldsFuncSeq(string(b), func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	solve(it)
}

func solve(fields iter.Seq[string]) {
	var ans1, ans2 int64
	visited := make(map[int64]bool)

	for field := range fields {
		left, right, ok := strings.Cut(field, "-")
		if !ok {
			continue
		}

		start, end := toInt(left), toInt(right)
		for times := 2; times <= len(right); times++ {
			for _, candidate := range next(start, end, times) {
				if !visited[candidate] {
					visited[candidate] = true
					ans2 += candidate
					if times == 2 {
						ans1 += candidate
					}
				}
			}
		}
	}

	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}

func next(start, end int64, times int) []int64 {
	var candidates []int64
	s := toString(start)
	n := len(s)

	if n%times != 0 {
		magic := (times - (n % times)) % times
		s = toString(int64(math.Pow10(n + magic - 1)))
		n += magic
	}

	part := s[:n/times]
	p := toInt(part)
	next := start

	for next < end {
		next = toInt(strings.Repeat(part, times))
		if next >= start && next <= end {
			candidates = append(candidates, next)
		}
		p++
		part = toString(p)
	}

	return candidates
}

func toInt(s string) int64 {
	i, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		log.Fatal(err)
	}
	return i
}

func toString(i int64) string {
	return strconv.FormatInt(i, 10)
}
