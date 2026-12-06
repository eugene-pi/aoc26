package main

import (
	"fmt"
	"io"
	"slices"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	solve("day02-small-1")
	solve("day02-small-2")
	solve("day02-small-3")
	solve("day02")
}

func solve(filename string) {
	fmt.Println(filename)
	result1, result2 := process(readInput(filename))
	fmt.Printf("Solved: %d and %d\n\n", result1, result2)
}

func index(bt byte) int {
	switch bt {
	case 'r':
		return 0
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		panic("unexpected color")
	}
}

func process(program []byte) (int, int) {
	s := []int{1, 2, 3, 4, 5, 6}
	res := 0
	// roygbvroygbvr
	// row - current color, column - next color
	moves := make([][]int, 6)

	// fill the move matrix: growing slices is for violet, and we are doing left cycle shift to make the upper rows
	for i := 5; i >= 0; i-- {
		moves[i] = slices.Clone(s)
		s = append(s, s[0])[1:]
	}
	//for i := range 6 {
	//	fmt.Println(moves[i])
	//}
	x := index('r')
	for _, c := range program {
		y := index(c)
		res += moves[x][y]
		x = y
	}
	// assume long string has all the colors: we will have mostly 6 transitions, and 5 transitions length of 5
	res2 := len(program)*6 - 5
	return res, res2
}

func readInput(filename string) []byte {
	file, _ := input.FS.Open(filename)
	out, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}
	_ = file.Close()
	return out
}
