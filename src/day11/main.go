package main

import (
	"bufio"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	// expected 3545
	solve("day11-small")
	solve("day11")
}

const (
	cmpEmpty uint8 = iota
	cmpGreater
	cmpLesser
)

type cmpOp uint8

type Operation struct {
	compare int64
	cmpOp   uint8
	operand int64
	sum     bool
}

func (o *Operation) Check(acc int64) bool {
	if o.cmpOp == cmpGreater {
		return acc > o.compare
	} else if o.cmpOp == cmpLesser {
		return acc < o.compare
	}
	return true
}

func (o *Operation) Apply(acc int64) int64 {
	if !o.Check(acc) {
		return acc
	}
	if o.sum {
		return acc + o.operand
	}
	return o.operand - acc
}

func (o *Operation) Reverse(res int64) []int64 {
	var acc int64
	if o.sum {
		acc = res - o.operand
	} else {
		acc = o.operand - res
	}
	if o.cmpOp == cmpEmpty {
		return []int64{acc}
	}
	accValid := o.Check(acc)
	resValid := !o.Check(res)
	if accValid && resValid {
		return []int64{acc, res}
	} else if accValid {
		return []int64{acc}
	} else if resValid {
		return []int64{res}
	}
	return []int64{}
}

func readInput(filename string) []Operation {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	out := make([]Operation, 0, 500)
	for scanner.Scan() {
		op := Operation{}
		ss := strings.Split(scanner.Text(), " ")
		if len(ss) > 5 {
			op.compare, _ = strconv.ParseInt(ss[8], 10, 64)
			if ss[7] == "<" {
				op.cmpOp = cmpLesser
			} else {
				op.cmpOp = cmpGreater
			}
		} else {
			op.cmpOp = cmpEmpty
		}
		if ss[2] == "acc" {
			op.sum = true
			op.operand, _ = strconv.ParseInt(ss[4], 10, 64)
		} else {
			op.sum = false
			op.operand, _ = strconv.ParseInt(ss[2], 10, 64)
		}
		out = append(out, op)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	_ = file.Close()

	return out
}

func estimateBoundary(program []Operation) int64 {
	rv := int64(0)
	for _, op := range program {
		if op.operand > 0 {
			rv += op.operand
		} else {
			rv += op.operand * int64(-1)
		}
		if op.compare > 0 {
			rv += op.compare
		} else if op.compare < 0 {
			rv += op.compare * int64(-1)
		}
	}
	if math.MaxInt64/4 < rv {
		fmt.Printf("Too big operands, we can have data loss")
	}
	return rv
}

type Piece struct {
	begin, end int64
	value      int64
}

func findPathCount(program []Operation, target int64) int64 {
	// I use my own maxInt and minInt to avoid overflows
	maxInt := estimateBoundary(program)
	minInt := maxInt * -1
	// 1 I store all possible solutions as combination of intervals .
	// 2 within each interval number of solutions equals to count stored in counts
	// 3 intervals holds splits, each value starts new interval. 0 interval always starts at minInt
	add := func(a, b int64) int64 {
		if a == maxInt || b == maxInt {
			return maxInt
		}
		if a == minInt || b == minInt {
			return minInt
		}
		return a + b
	}
	sub := func(a, b int64) int64 {
		if a == maxInt || b == minInt {
			return maxInt
		}
		if a == minInt || b == maxInt {
			return minInt
		}
		return a - b
	}
	// turns pieces back into sorted intervals
	connectPieces := func(ps []Piece) ([]int64, []int64) {
		delta := map[int64]int64{maxInt: 0} // maxInt is always the last boundary
		for _, p := range ps {
			if p.begin < p.end {
				delta[p.begin] += p.value
				delta[p.end] -= p.value
			}
		}
		intervals := make([]int64, 0)
		counts := make([]int64, 0)
		prev, cur := minInt, int64(0)
		for _, x := range slices.Sorted(maps.Keys(delta)) {
			if x > prev {
				n := len(counts)
				if n > 0 && counts[n-1] == cur {
					//extend previous interval - override right bound with new value
					intervals[n-1] = x // merge neighbours with equal value
				} else {
					intervals = append(intervals, x)
					counts = append(counts, cur)
				}
			}
			cur += delta[x]
			prev = x
		}
		return intervals, counts
	}

	intervals := []int64{maxInt}
	counts := []int64{1}
	for _, op := range program {
		lo := minInt
		pieces := make([]Piece, 0, len(intervals))
		for i, hi := range intervals {
			w := counts[i]
			// [alo, ahi): the part of [lo, hi) where the condition holds
			alo, ahi := lo, hi
			switch op.cmpOp {
			case cmpLesser:
				ahi = min(hi, op.compare)
			case cmpGreater:
				alo = max(lo, op.compare+1)
			}
			if alo < ahi {
				moved := Piece{value: w}
				if op.sum {
					moved.begin, moved.end = add(alo, op.operand), add(ahi, op.operand)
				} else { // [a, b) -> [k-b+1, k-a+1)
					moved.begin, moved.end = sub(op.operand+1, ahi), sub(op.operand+1, alo)
				}
				pieces = append(pieces, moved)
				if lo < alo { // left leftover (for acc > c)
					pieces = append(pieces, Piece{lo, alo, w})
				}
				if ahi < hi { // right leftover (for acc < c)
					pieces = append(pieces, Piece{ahi, hi, w})
				}
			} else {
				pieces = append(pieces, Piece{lo, hi, w}) // condition false everywhere here
			}
			lo = hi
		}
		intervals, counts = connectPieces(pieces)
	}

	for i, end := range intervals {
		if end > target {
			return counts[i]
		}
	}
	panic("out of range")
}

func solve(filename string) {
	fmt.Println(filename)
	result1, result2 := process(readInput(filename))
	fmt.Printf("Solved: %v and %v\n\n", result1, result2)
}

func findAllPathNaive(program []Operation, target int64) int64 {
	values := []int64{target}
	for i := len(program) - 1; i >= 0; i-- {
		newValues := make([]int64, 0, len(values)*2)
		for _, val := range values {
			more := program[i].Reverse(val)
			if len(more) > 0 {
				newValues = append(newValues, more...)
			}
		}
		fmt.Printf("Step %d, options %d ", i, len(newValues))
		values = newValues
		fmt.Println(" - done")
	}
	return int64(len(values))
}

func process(program []Operation) (int64, int64) {
	acc := int64(2026)
	for _, op := range program {
		acc = op.Apply(acc)
	}
	if len(program) < 50 {
		fmt.Printf("part#2 naive %d ", findAllPathNaive(program, 2026))
	}

	return acc, findPathCount(program, 2026)
}
