package main

import (
	"bufio"
	"fmt"

	"slices"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	solve("day03-small-1")
	solve("day03-small-2")
	solve("day03-small-3")
	solve("day03-small-4")
	solve("day03-small-5")
	solve("day03-small-6")
	solve("day03")
}

func solve(filename string) {
	fmt.Println(filename)
	result1, result2 := process(readInput(filename))
	fmt.Printf("Solved: %d and %d\n\n", result1, result2)
}

func isSquare(grid [][]byte, xPos, yPos, size int) bool {
	x := []int{xPos, xPos + size, xPos + size}
	y := []int{yPos + size, yPos, yPos + size}
	if grid[x[0]][y[0]] == '#' &&
		grid[x[1]][y[1]] == '#' &&
		grid[x[2]][y[2]] == '#' {
		return true
	}
	return false
}

func countRotatedSquares(grid [][]byte, xPos, yPos int) int {
	n := len(grid[0])
	count := 0
	for x2 := xPos + 1; x2 < n; x2++ {
		for y2 := yPos + 1; y2 < n; y2++ {
			if grid[x2][y2] == '#' {
				//check 3 and 4
				dx := x2 - xPos
				dy := y2 - yPos
				x3 := x2 - dy
				y3 := y2 + dx
				x4 := xPos - dy
				y4 := yPos + dx
				x32 := x4 + dx
				y32 := y4 + dy
				if x3 != x32 || y3 != y32 {
					panic("wrong calc")
				}
				//if x3 < 0 || y3 < 0 || x3 >= n || y3 >= n || x4 < 0 || y4 < 0 || x4 >= n || y4 >= n {
				if x3 < 0 || y3 >= n || x4 < 0 || y4 >= n {
					continue
				}
				if grid[x3][y3] == '#' && grid[x4][y4] == '#' {
					count += 1
				}
			}
		}
	}
	return count
}

func CheckPos(grid [][]byte, xPos, yPos int) (int, int) {
	count := 0
	n := len(grid[0])
	maxSize := min(n-xPos, n-yPos)
	for size := 1; size < maxSize; size++ {
		if isSquare(grid, xPos, yPos, size) {
			count += 1
		}
	}
	countRotated := countRotatedSquares(grid, xPos, yPos)
	return count, countRotated
}

func process(grid [][]byte) (int, int) {
	n := len(grid[0])
	res, resRotated := 0, 0
	for i := range n {
		fmt.Println(string(grid[i]))
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if grid[x][y] == '#' {
				r1, r2 := CheckPos(grid, x, y)
				res += r1
				resRotated += r2
			}
		}
	}
	return res, res + resRotated
}

func readInput(filename string) [][]byte {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	out := make([][]byte, 0)
	for scanner.Scan() {
		out = append(out, slices.Clone(scanner.Bytes()))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	_ = file.Close()
	return out
}
