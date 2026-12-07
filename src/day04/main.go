package main

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	solve("day04-small-1")
	solve("day04-small-2")
	solve("day04")
}

func solve(filename string) {
	fmt.Println(filename)
	result1, result2 := process(readInput(filename))
	fmt.Printf("Solved: %d and %d\n\n", result1, result2)
}

func IsProgramAvailable(barcode string, k int) bool {
	n := len(barcode)
	buf := make([]byte, k)
	for i := range n {
		ch := barcode[i]
		pos := i % k
		if ch == '?' {
			continue
		}
		if buf[pos] == 0 {
			buf[pos] = ch
		} else if buf[pos] == ch {
			continue
		} else {
			return false
		}
	}
	return true
}

func GetMinProgramLen(barcode string, start int) int {
	n := len(barcode)
	for k := start; k < n; k++ {
		if IsProgramAvailable(barcode, k) {
			return k
		}
	}
	return n
}

func process(barcodes []string) (int, int) {
	total := 0
	maxLen := 0
	sb := strings.Builder{}
	for _, barcode := range barcodes {
		sb.WriteString(barcode)
		l := GetMinProgramLen(barcode, 1)
		total += l
		maxLen = max(maxLen, l)
	}
	total2 := GetMinProgramLen(sb.String(), maxLen)
	return total, total2
}

func readInput(filename string) []string {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	out := make([]string, 0)
	for scanner.Scan() {
		out = append(out, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	_ = file.Close()
	return out
}
