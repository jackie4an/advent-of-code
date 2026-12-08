package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"

	"aoc"
)

const (
	year = 2026
	day  = 8
)

const wtf = 100_000_000_000_000

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.Split(b, []byte{'\n'}))
}

func solve(in [][]byte) {
	seed, start, length := parse(in)
	fmt.Printf("part1: %s\npart2: %s\n",
		eval(seed, start, length),
		eval(seed, start+wtf, length),
	)
}

func eval(seed []byte, start, length int) []byte {
	seedLen := len(seed)
	end := start + length
	maxStep := maxStep(seedLen, end+1)
	maxLen := maxStep*2 - 1
	for i := 0; len(seed) < maxLen; i++ {
		window := seed[i : 2*i+1]
		for _, w := range slices.Backward(window) {
			seed = append(seed, w)
		}
	}
	actualSeedSize := fn(maxStep, seedLen)
	partStart := actualSeedSize - maxStep
	delta := start - partStart
	var ans []byte
	if delta < 0 {
		l := maxLen - length - delta
		ans = append(seed[l:maxLen], seed[maxLen-maxStep+delta:maxLen-maxStep]...)
	} else {
		r := maxLen - delta
		l := r - length
		ans = seed[l:r]
	}
	slices.Reverse(ans)
	return ans
}

func maxStep(seedLen, size int) int {
	sd := math.Sqrt(1 - 8*float64(seedLen-size))
	return int((1 + sd) / 2)
}

func fn(step, seedLen int) int {
	return (step*step+step)/2 + seedLen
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
