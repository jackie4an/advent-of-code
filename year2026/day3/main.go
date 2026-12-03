package main

import (
	"aoc"
	"bytes"
	"cmp"
	"fmt"
	"os"
	"slices"
)

const (
	year = 2026
	day  = 3
)

var t = `#.#.#
.....
#.#.#
.....
#.#.#
`

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.Fields(b))
}

const (
	ground = '.'
	tree   = '#'
)

type point struct {
	x, y int
}

func solve(grid [][]byte) {
	var (
		ty   []point
		ans1 int
	)

	n, m := len(grid), len(grid[0])
	for i := range n {
		for j := range m {
			if grid[i][j] == tree {
				ty = append(ty, point{x: j, y: i})
			}
		}
	}

	tx := make([]point, len(ty))
	copy(tx, ty)
	slices.SortFunc(tx, func(a, b point) int {
		if a.x == b.x {
			return cmp.Compare(a.y, b.y)
		}
		return cmp.Compare(a.x, b.y)
	})

	for _, p := range ty {
		for i, j := 1, 1; i+p.x < m && j+p.y < n; i, j = i+1, j+1 {
			curr := point{x: i + p.x, y: j + p.y}
			if slices.Contains(ty, curr) && slices.Contains(ty, point{x: p.x, y: j + p.y}) &&
				slices.Contains(ty, point{x: i + p.x, y: p.y}) {
				ans1++
			}
		}
	}

	fmt.Printf("part1: %d\n", ans1)
}

func binarySearch(trees []point, target point, fn func(a, target point) int) []point {
	lower, upper := lowerIndex(trees, target, fn), upperIndex(trees, target, fn)
	var res []point
	for lower != -1 && lower <= upper {
		res = append(res, trees[lower])
		lower++
	}
	return res
}

func upperIndex(trees []point, target point, fn func(a, target point) int) int {
	idx := -1
	l, r := 0, len(trees)-1
	for l < r {
		mid := (r + l) / 2
		switch fn(trees[mid], target) {
		case 0:
			idx = mid
			l = mid + 1
		case 1:
			r = mid - 1
		case -1:
			l = mid + 1
		}
	}
	return idx
}

func lowerIndex(trees []point, target point, fn func(a, target point) int) int {
	idx := -1
	l, r := 0, len(trees)-1
	for l < r {
		mid := (r + l) / 2
		switch fn(trees[mid], target) {
		case 0:
			idx = mid
			r = mid - 1
		case 1:
			r = mid - 1
		case -1:
			l = mid + 1
		}
	}
	return idx
}

func cmpX(a, t point) int {
	return cmp.Compare(a.x, t.x)
}

func cmpY(a, t point) int {
	return cmp.Compare(a.y, t.y)
}
