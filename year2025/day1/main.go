package main

import (
	"fmt"
	"iter"
	"log"
	"os"
	"strconv"
	"strings"

	"aoc"
)

const (
	year = 2025
	day  = 1
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	s := string(b)
	solve(strings.FieldsSeq(s))
}

func solve(fields iter.Seq[string]) {
	n, curr, ans1, ans2 := 100, 50, 0, 0
	for line := range fields {
		dir := line[:1]
		num, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Fatal(err)
		}
		ans2 += num / n
		num %= n
		switch dir {
		case "R":
			curr += num
			if curr >= 100 {
				ans2++
			}
			curr %= n
		case "L":
			old := curr
			curr -= num
			if old != 0 && curr <= 0 {
				ans2++
			}
			curr = (curr + n) % n
		default:
			log.Fatal("unknwn direction:", dir)
		}
		if curr == 0 {
			ans1++
		}
	}
	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}
