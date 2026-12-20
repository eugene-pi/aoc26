package main

import (
	"bufio"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	solve("day08-small")
	solve("day08")
}

const extraOffset = 100000000000000

type Input struct {
	s   string
	pos int
	l   int
}

func ParseInput(seed string, sPos string, length string) Input {
	s1, ok1 := strings.CutPrefix(seed, "Seed: ")
	s2, ok2 := strings.CutPrefix(sPos, "Password start: ")
	s3, ok3 := strings.CutPrefix(length, "Password length: ")
	if !ok1 || !ok2 || !ok3 {
		panic("unable to parse input strings")
	}
	pos, _ := strconv.Atoi(s2)
	l, _ := strconv.Atoi(s3)
	return Input{
		s:   s1,
		pos: pos,
		l:   l,
	}
}

func extend(s string, step int) string {
	sub := s[step-1 : 2*step-1]
	bt := []byte(sub)
	slices.Reverse(bt)
	return s + string(bt)
}

func readInput(filename string) Input {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	scanner.Scan()
	s1 := scanner.Text()
	scanner.Scan()
	s2 := scanner.Text()
	scanner.Scan()
	s3 := scanner.Text()
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	_ = file.Close()
	return ParseInput(s1, s2, s3)
}

func solve(filename string) {
	fmt.Println(filename)
	res1, res2 := process(readInput(filename))
	fmt.Printf("Solved: %v\t%v\n\n", res1, res2)
}

func process2(input Input) string {
	// we will look for symbols one by one
	// to avoid problems with substrings made withi different steps
	// so we build acc array of step bounds ...
	allPos := mapSteps(input.s, input.pos+input.l-1)
	res := make([]byte, input.l)
	for i := range input.l {
		// and walk left for every char in passwords
		res[i] = charAt(input.s, input.pos+i-1, allPos)
	}
	return string(res)
}

// fills acc array of last positions
func mapSteps(s string, maxpos int) []int {
	lastPos := len(s) - 1
	allPos := make([]int, 1, 100)
	allPos[0] = lastPos
	step := 0
	for ; lastPos < maxpos; step++ {
		lastPos += step + 1
		allPos = append(allPos, lastPos)
	}
	return allPos
}

// move left step by step
func charAt(s string, pos int, allPos []int) byte {
	mxStep := len(allPos)
	for step := mxStep - 1; step >= 0; step-- {
		if allPos[step] < pos {
			off := allPos[step+1] - pos // position  of symbol within string appended on that step
			pos = step + off            //- 1
			if pos < len(s) {
				return s[pos]
			}
		}
	}
	// unreachable
	return s[pos]
}

/* recursive version
func charAt(s string, pos int) byte {
	// 1. Find step for current char pos
	lastPos := len(s) - 1
	step := 0
	for ; lastPos < pos; step++ {
		lastPos += step + 1
	}
	off := lastPos - pos
	prevPos := step + off - 1
	if prevPos < len(s) {
		return s[prevPos]
	}
	return charAt(s, prevPos)
}
*/

func process(input Input) (string, string) {
	s := input.s
	for step := 1; len(s) < input.pos+input.l; step++ {
		s = extend(s, step)
	}
	s1 := s[input.pos-1 : input.pos+input.l-1]
	s2 := process2(Input{
		s:   input.s,
		pos: input.pos + extraOffset,
		l:   input.l,
	})
	return s1, s2
}
