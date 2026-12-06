package main

import (
	"aoc"
	"fmt"
	"iter"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	year = 2026
	day  = 6
)

var b = []byte(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(strings.FieldsSeq(string(b)))
}

func solve(fields iter.Seq[string]) {
	adj := make(map[int][]int)
	for field := range fields {
		u, v := parse(field)
		adj[u] = append(adj[u], v...)
		for i := range v {
			adj[v[i]] = append(adj[v[i]], u)
		}
	}

	var ans1 int
	radius := math.MaxInt
	for u := range adj {
		if emax := bfs(adj, u); emax < radius {
			radius = emax
			ans1 = u
		}
	}

	ans2 := 0
	fmt.Printf("part1: %d\npart2: %d\n", ans1, ans2)
}

func bfs(g map[int][]int, s int) int {
	p := map[int]int{s: 0}
	que := []int{s}
	emax := 0
	for head := 0; head < len(que); head++ {
		u := que[head]
		for _, v := range g[u] {
			if _, seen := p[v]; seen {
				continue
			}
			que = append(que, v)
			p[v] = p[u] + 1
			if p[v] > emax {
				emax = p[v]
			}
		}
	}
	return emax
}

func parse(s string) (int, []int) {
	l, r, ok := strings.Cut(s, "-")
	if !ok {
		log.Fatalf("can't parse: %s", s)
	}
	u := toInt(l)
	n := strings.Split(r, ",")
	v := make([]int, len(n))
	for i := range n {
		v[i] = toInt(n[i])
	}
	return u, v
}

func toInt(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return i
}
