package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	solve("day05-small")
	solve("day05")
}

const (
	OpCodeMult uint8 = iota
	OpCodeDiv
	OpCodeReplace
	OpCodeAppend
	OpCodeRemove
	OpCodeOct
)

type Value struct {
	v  string
	v2 int64
}

type Operation struct {
	op     Value
	opCode uint8
}

func (o *Operation) Do(v Value) Value {
	switch o.opCode {
	case OpCodeAppend:
		s := v.v + o.op.v
		if v.v2 == int64(0) {
			s = o.op.v
		}
		i, _ := strconv.Atoi(s)
		return Value{s, int64(i)}
	case OpCodeRemove:
		n := len(v.v)
		if n > 1 {
			s := v.v[:n-1]
			i, _ := strconv.Atoi(s)
			return Value{s, int64(i)}
		} else {
			return Value{"0", int64(0)}
		}
	case OpCodeOct:
		s := strconv.FormatInt(v.v2, 8)
		i, _ := strconv.ParseInt(s, 10, 64)
		s = strconv.FormatInt(i, 10)
		return Value{s, i}
	case OpCodeReplace:
		s := strings.ReplaceAll(v.v, o.op.v, strconv.FormatInt(o.op.v2, 10))
		i, _ := strconv.Atoi(s)
		return Value{s, int64(i)}
	case OpCodeMult:
		i := v.v2 * o.op.v2
		s := strconv.FormatInt(i, 10)
		return Value{s, i}
	case OpCodeDiv:
		i := v.v2 / o.op.v2
		s := strconv.FormatInt(i, 10)
		return Value{s, i}
	}
	//unreachable
	return Value{"0", int64(0)}
}

func solve(filename string) {
	fmt.Println(filename)
	result1, result2 := process(readInput(filename))
	fmt.Printf("Solved: %d and %d\n\n", result1, result2)
}

// dive dives fixed number of levels
func dive(v Value, nestLevel int, ops []Operation, res map[int64]bool) {
	if nestLevel == 0 {
		return
	}
	for _, op := range ops {
		v2 := op.Do(v)
		res[v2.v2] = true
		dive(v2, nestLevel-1, ops, res)
	}
}

// dive2 dives looking for values up to the specified one, skips duplicates and others
func dive2(v Value, maxValue int64, ops []Operation, res map[int64]bool) {
	for _, op := range ops {
		v2 := op.Do(v)
		if v2.v2 > maxValue { // too much
			continue
		}
		if val, found := res[v2.v2]; found == true && val == true { // already been there
			continue
		}
		res[v2.v2] = true
		dive2(v2, maxValue, ops, res)
	}
}

func checkOct(ops []Operation) {
	v10 := Value{
		v:  "0",
		v2: 0,
	}
	v11 := ops[0].Do(v10)
	v12 := ops[4].Do(v11)
	v13 := ops[5].Do(v12)
	fmt.Printf("%v\n", v13)
}

func process(ops []Operation) (int64, int64) {
	total := int64(0)
	total2 := int64(0)
	mp := make(map[int64]bool)
	v := Value{
		v:  "0",
		v2: 0,
	}
	dive(v, 3, ops, mp)
	for k := range mp {
		total += k
	}
	// part 2
	mp2 := make(map[int64]bool)
	dive2(v, int64(9999), ops, mp2)
	for k := range mp2 {
		total2 += k
	}
	return total, total2
}

func readInput(filename string) []Operation {
	file, _ := input.FS.Open(filename)
	buf, err := io.ReadAll(file)
	if err != nil {
		panic(err)
	}
	ops := make([]Operation, 0, 10)
	for _, s := range strings.Split(string(buf), " ") {
		s, _ = strings.CutPrefix(s, "[")
		s, _ = strings.CutSuffix(s, "]")
		if s == "oct" {
			ops = append(ops, Operation{Value{"0", 0}, OpCodeOct})
		} else if s == "bksp" {
			ops = append(ops, Operation{Value{"0", 0}, OpCodeRemove})
		} else if s[0] == '*' {
			i := int64(s[1] - '0')
			ops = append(ops, Operation{Value{s[1:], i}, OpCodeMult})
		} else if s[0] == '/' {
			i := int64(s[1] - '0')
			ops = append(ops, Operation{Value{s[1:], i}, OpCodeDiv})
		} else if len(s) == 1 {
			i := int64(s[0] - '0')
			ops = append(ops, Operation{Value{s, i}, OpCodeAppend})
		} else {
			var from, to int
			fmt.Sscanf(s, "%d->%d", &from, &to)
			ops = append(ops, Operation{Value{string(s[0]), int64(to)}, OpCodeReplace})
		}
	}
	_ = file.Close()
	return ops
}
