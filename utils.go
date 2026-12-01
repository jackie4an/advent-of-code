package aoc

import (
	"log"
	"path"
	"strconv"
)

const (
	Dir           = "day"
	InputFilename = "input.txt"
)

func InputPath(day int) string {
	return path.Join(InputDir(day), InputFilename)
}

func InputDir(day int) string {
	return Dir + strconv.Itoa(day)
}

func Must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}
