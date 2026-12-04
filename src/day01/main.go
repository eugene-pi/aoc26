package main

import (
	"bufio"
	"fmt"
	"sort"
	"strconv"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	solve("day01-small")
	solve("day01")
}

func solve(filename string) {
	fmt.Println(filename)
	result1, result2 := process(readInput(filename))
	fmt.Printf("Solved: %d and %d\n\n", result1, result2)
}

func process(data []int) (int64, int64) {
	mp := make(map[int]int)
	for _, v := range data {
		mp[v] += 1
	}
	kvs := make([]KV, 0, len(mp))
	for k, v := range mp {
		kvs = append(kvs, KV{k, v})
	}
	sort.Slice(kvs, func(i1, i2 int) bool {
		return kvs[i1].value >= kvs[i2].value
	})
	if len(kvs) < 3 {
		panic("not enough keys")
	}
	return int64(kvs[0].key) * int64(kvs[1].key) * int64(kvs[2].key),
		int64(kvs[len(kvs)-1].key) * int64(kvs[len(kvs)-2].key) * int64(kvs[len(kvs)-3].key)
}

type KV struct {
	key   int
	value int
}

func readInput(filename string) []int {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	out := make([]int, 0, 1000)
	for scanner.Scan() {
		s := scanner.Text()
		v, _ := strconv.Atoi(s)
		out = append(out, v)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	file.Close()
	return out
}
