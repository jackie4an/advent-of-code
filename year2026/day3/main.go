package main

import (
	"bytes"
	"fmt"
	"os"

	"aoc"
)

const (
	year = 2026
	day  = 3
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.Fields(b))
}

const (
	ground = '.'
	tree   = '#'
)

func solve(grid [][]byte) {
	type point struct {
		y, x int
	}

	var (
		ty   []point
		ans1 int
		ans2 int
	)

	n, m := len(grid), len(grid[0])
	cache := make(map[point]bool)
	for y := range n {
		for x := range m {
			if grid[y][x] == tree {
				p := point{y: y, x: x}
				ty = append(ty, p)
				cache[p] = true
			}
		}
	}

	for i := range ty {
		for j := i + 1; j < len(ty); j++ {
			a, c := ty[i], ty[j]
			by := a.y + c.y + a.x - c.x
			dy := a.y + c.y - a.x + c.x
			bx := a.x + c.x - a.y + c.y
			dx := a.x + c.x + a.y - c.y
			if by%2 != 0 || dy%2 != 0 || bx%2 != 0 || dx%2 != 0 {
				continue
			}
			b := point{y: by / 2, x: bx / 2}
			d := point{y: dy / 2, x: dx / 2}
			if cache[b] && cache[d] {
				ans2++
				dx := a.x - c.x
				dy := a.y - c.y
				if dx == dy || dx == -dy {
					ans1++
				}
			}
		}
	}

	fmt.Printf("part1: %d\npart2: %d\n", ans1/2, ans2/2)
}
