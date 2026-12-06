package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"aoc"
)

const (
	year = 2026
	day  = 5
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(strings.Fields(string(b)))
}

func solve(buttons []string) {
	var ops []op
	for _, btn := range buttons {
		ops = append(ops, parse(btn))
	}

	var (
		ans1 int64
		ans2 int64
	)
	start := "0"
	seen := map[string]bool{start: true}
	pressed := map[string]int{start: 0}
	que := []string{start}
	for head := 0; head < len(que); head++ {
		u := que[head]
		for _, op := range ops {
			v := op(u)
			if !seen[v] && toInt(v) <= 9999 {
				que = append(que, v)
				seen[v] = true
				pressed[v] = pressed[u] + 1
				if pressed[v] <= 3 {
					ans1 += toInt(v)
				}
				ans2 += toInt(v)
			}
		}
	}

	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}

type op func(string) string

func parse(button string) op {
	switch {
	case button[1] == '*':
		return func(s string) string {
			x := button[2:3]
			if s == "0" {
				return s
			}
			return toString(toInt(s) * toInt(x))
		}
	case button[1] == '/':
		return func(s string) string {
			x := button[2:3]
			if s == "0" {
				return s
			}
			return toString(toInt(s) / toInt(x))
		}
	case strings.Contains(button, "->"):
		return func(s string) string {
			old, new := button[1:2], button[4:5]
			if !strings.Contains(s, old) {
				return s
			}
			return strings.ReplaceAll(s, old, new)
		}
	case strings.Contains(button, "oct"):
		return func(s string) string {
			return strconv.FormatInt(int64(toInt(s)), 8)
		}
	case strings.Contains(button, "bksp"):
		return func(s string) string {
			if s == "0" || len(s) == 1 {
				return "0"
			}
			return s[:len(s)-1]
		}
	default:
		return func(s string) string {
			x := button[1:2]
			if s == "0" {
				return x
			}
			return s + x
		}
	}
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
