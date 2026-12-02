package aoc

import (
	"log"
	"path"
	"strconv"
)

const (
	yearDir       = "year"
	dayDir        = "day"
	inputFilename = "input.txt"
)

func InputPath(year, day int) string {
	return path.Join(
		yearDir+strconv.Itoa(year),
		dayDir+strconv.Itoa(day),
		inputFilename,
	)
}

func Must[T any](v T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return v
}
