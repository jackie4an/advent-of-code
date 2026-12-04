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
	day  = 4
)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.Fields(b))
}

func solve(grid [][]byte) {
	var (
		ans1 int
		ans2 int
	)

	g := make([][]int, len(grid))
	for i := range g {
		g[i] = make([]int, len(grid[i]))
	}
	candidates := [][2]int{}

	// part1
	for y := range grid {
		for x := range grid[y] {
			if grid[y][x] == '@' {
				var n int
				for dy, dx := range walk(y, x, len(grid), len(grid[y])) {
					if grid[dy][dx] == '@' {
						n++
					}
				}
				g[y][x] = n
				if n < 4 {
					ans1++
					candidates = append(candidates, [2]int{y, x})
				}
			}
		}
	}

	// part2
	visited := make(map[[2]int]bool)
	for _, c := range candidates {
		if !visited[c] {
			ans2 += bfs(visited, g, c)
		}
	}

	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}

func bfs(visited map[[2]int]bool, g [][]int, c [2]int) int {
	var deleted int
	que := [][2]int{c}
	visited[c] = true
	for head := 0; head < len(que); head++ {
		u := que[head]
		y, x := u[0], u[1]
		for dy, dx := range walk(y, x, len(g), len(g[y])) {
			v := [2]int{dy, dx}
			if g[dy][dx] == 0 || visited[v] {
				continue
			}
			g[dy][dx]--
			if g[dy][dx] < 4 {
				visited[v] = true
				que = append(que, v)
			}
		}
		g[y][x] = 0
		deleted++
	}
	return deleted
}

// (y, x)
var directions = [][]int{
	{-1, 0},  // N
	{-1, 1},  // NE
	{0, 1},   // E
	{1, 1},   // SE
	{1, 0},   // S
	{1, -1},  // SW
	{0, -1},  // W
	{-1, -1}, // NW
}

func walk(y, x, n, m int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for _, d := range directions {
			dy, dx := y+d[0], x+d[1]
			if dy < 0 || dy >= n ||
				dx < 0 || dx >= m {
				continue
			}
			if !yield(dy, dx) {
				return
			}
		}
	}
}
