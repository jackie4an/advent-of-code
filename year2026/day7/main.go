package main

import (
	"aoc"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	year = 2026
	day  = 7
)

var b = []byte(`A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(strings.Split(string(b), "\n"))
}

type edge struct {
	u, v string
	w    [2]int
}

func solve(fields []string) {
	nodes := make(map[string][2]int)
	edges := make(map[string][]edge)

	for _, field := range fields {
		s := strings.Split(field, " ")
		switch {
		case slices.Contains(s, "at"):
			nodes[s[0]] = toPoint(s[3])
		case slices.Contains(s, "from"):
			e := edge{u: s[0], v: s[4], w: toPoint(s[2])}
			edges[s[0]] = append(edges[s[0]], e)
		case slices.Contains(s, "between"):
			e1 := edge{u: s[0], v: s[3]}
			e2 := edge{u: s[0], v: s[5]}
			edges[s[0]] = append(edges[s[0]], e1, e2)
		}
	}

	var dfs func(u string) [2]int
	dfs = func(u string) [2]int {
		if p, ok := nodes[u]; ok {
			return p
		}
		switch len(edges[u]) {
		case 1:
			e := edges[u][0]
			return from(e.w, dfs(e.v))
		case 2:
			e1, e2 := edges[u][0], edges[u][1]
			return between(dfs(e1.v), dfs(e2.v))
		default:
			log.Fatalf("unknown len from %s: %d", u, len(edges[u]))
			return [2]int{}
		}
	}

	p := dfs("SHOVEL")
	fmt.Println(p)
}

func from(p1, p2 [2]int) [2]int {
	return [2]int{p1[0] + p2[0], p1[1] + p2[1]}
}

func between(p1, p2 [2]int) [2]int {
	return [2]int{(p1[0] + p2[0]) / 2, (p1[1] + p2[1]) / 2}
}

func toPoint(s string) [2]int {
	xs, ys, ok := strings.Cut(s, ",")
	if !ok {
		log.Fatalf("invalid point: %s", s)
	}
	x, err := strconv.Atoi(xs)
	if err != nil {
		log.Fatal(err)
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		log.Fatal(err)
	}
	return [2]int{x, y}
}
