package main

import (
	"aoc"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

const (
	year = 2026
	day  = 5
)

var t = `[9] [*9] [/2] [1->9] [oct] [bksp]`

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(strings.Fields(string(b)))
}

type op interface {
	do(string) (string, bool)
}

type insert struct {
	x string
}

func (i insert) do(s string) (string, bool) {
	if s == "0" {
		return i.x, true
	}
	return s + i.x, true
}

type mul struct {
	x string
}

func (m mul) do(s string) (string, bool) {
	if s == "0" {
		return s, false
	}
	return toString(toInt(s) * toInt(m.x)), true
}

type div struct {
	x string
}

func (d div) do(s string) (string, bool) {
	if s == "0" {
		return s, false
	}
	return toString(toInt(s) / toInt(d.x)), true
}

type replace struct {
	old, new string
}

func (r replace) do(s string) (string, bool) {
	if !strings.Contains(s, r.old) {
		return s, false
	}
	return strings.ReplaceAll(s, r.old, r.new), true
}

type oct struct{}

func (o oct) do(s string) (string, bool) {
	after := strconv.FormatInt(int64(toInt(s)), 8)
	if s == after {
		return s, false
	}
	return after, true
}

type bksp struct{}

func (b bksp) do(s string) (string, bool) {
	if s == "0" || len(s) == 1 {
		return "0", false
	}
	return s[:len(s)-1], true
}

func parse(button string) op {
	switch {
	case button[1] == '*':
		return mul{x: button[2:3]}
	case button[1] == '/':
		return div{x: button[2:3]}
	case strings.Contains(button, "->"):
		return replace{old: button[1:2], new: button[4:5]}
	case strings.Contains(button, "oct"):
		return oct{}
	case strings.Contains(button, "bksp"):
		return bksp{}
	default:
		return insert{x: button[1:2]}
	}
}

func solve(buttons []string) {
	var (
		ops        []op
		candidates []op
	)

	start := "0"
	for _, btn := range buttons {
		op := parse(btn)
		ops = append(ops, op)
		if _, ok := op.do(start); ok {
			candidates = append(candidates, op)
		}
	}

	var ans1 int64
	seen := make(map[string]bool)
	seen[start] = true
	for _, c := range candidates {
		first, _ := c.do(start)
		if !seen[first] {
			seen[first] = true
			ans1 += int64(toInt(first))
		}

		for k := 1; k <= 2; k++ {
			for _, perm := range genPerm(ops, k) {
				next := first
				for _, op := range perm {
					next, _ = op.do(next)
				}
				if !seen[next] {
					seen[next] = true
					ans1 += int64(toInt(next))
				}
			}
		}
	}

	fmt.Printf("part1: %d\n", ans1)
}

func genPerm(ops []op, k int) [][]op {
	res := make([][]op, 0)
	curr := make([]op, 0)
	recPerm(&res, &ops, &curr, k)
	return res
}

func recPerm(res *[][]op, ops, curr *[]op, k int) {
	for _, o := range *ops {
		*curr = append(*curr, o)
		if len(*curr) == k {
			p := make([]op, k)
			copy(p, *curr)
			*res = append(*res, p)
		} else {
			recPerm(res, ops, curr, k)
		}
		*curr = (*curr)[:len(*curr)-1]
	}
}

func toInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return i
}

func toString(i int) string {
	return strconv.Itoa(i)
}
