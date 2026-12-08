package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"

	"aoc"
)

const (
	year = 2026
	day  = 8
)

const t = 100_000_000_000_000

var b = []byte(`Seed: abcde
Password start: 60
Password length: 8`)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.Split(b, []byte{'\n'}))
}

func solve(in [][]byte) {
	seed, s, l := parse(in)
	minSize := s + l
	for i := 0; len(seed) < minSize; i++ {
		win := seed[i : 2*i+1]
		for _, w := range slices.Backward(win) {
			seed = append(seed, w)
		}
	}
	ans1 := seed[s:minSize]
	fmt.Printf("part1: %s\n", ans1)
}

func parse(in [][]byte) ([]byte, int, int) {
	_, seed, ok := bytes.Cut(in[0], []byte{' '})
	if !ok {
		log.Fatalf("failed to cut: %s", in[0])
	}
	_, s, ok := bytes.Cut(in[1], []byte{':', ' '})
	if !ok {
		log.Fatalf("failed to cut: %s", in[1])
	}
	_, l, ok := bytes.Cut(in[2], []byte{':', ' '})
	if !ok {
		log.Fatalf("failed to cut: %s", in[2])
	}
	return seed, toInt(s) - 1, toInt(l)
}

func toInt(b []byte) int {
	i, err := strconv.Atoi(string(b))
	if err != nil {
		log.Fatalf("failed to convert to int: %s", b)
	}
	return i
}
