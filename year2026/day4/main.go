package main

import (
	"bytes"
	"fmt"
	"iter"
	"os"

	"aoc"
)

const (
	year = 2026
	day  = 4
)

var t = []byte(`rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`)

func main() {
	b := aoc.Must(os.ReadFile(aoc.InputPath(year, day)))
	solve(bytes.FieldsSeq(b))
}

func solve(fields iter.Seq[[]byte]) {
	var ans1 int

	for barcode := range fields {
		ans1 += verify(barcode)
	}

	fmt.Printf("par1: %d\n", ans1)
}

func verify(barcode []byte) int {
	for i := 0; i < len(barcode)-1; i++ {
		if matches(barcode, i+1) {
			return i + 1
		}
	}
	return len(barcode)
}

func matches(barcode []byte, from int) bool {
	size := from
	mask := make([]byte, size)
	copy(mask, barcode[:from])
	for i := from; i < len(barcode); i += size {
		if !compare(mask, barcode[i:min(i+size, len(barcode))]) {
			return false
		}
	}
	return true
}

func compare(mask, part []byte) bool {
	for i := range part {
		if mask[i] != '?' {
			if part[i] == '?' {
				continue
			} else if mask[i] != part[i] {
				return false
			}
		} else { // mask[i] == '?'
			mask[i] = part[i]
		}
	}
	return true
}
