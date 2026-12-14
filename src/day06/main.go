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
	solve("day06-small")
	solve("day06")
}

type Vertex struct {
	v    int
	conn []*Vertex
	n    int
}

type Point struct{ x, y int }

type Layout map[int]Point

type Edge struct {
	n1 int
	n2 int
}

func Connect(v1 *Vertex, v2 *Vertex) {
	found := false
	for _, v := range v1.conn {
		if v.v == v2.v {
			found = true
			break
		}
	}
	if !found {
		v1.conn = append(v1.conn, v2)
		v1.n = len(v1.conn)
	}
	found = false
	for _, v := range v2.conn {
		if v.v == v1.v {
			found = true
			break
		}
	}
	if !found {
		v2.conn = append(v2.conn, v1)
		v2.n = len(v2.conn)
	}
}

func MakeVertex(v int) *Vertex {
	return &Vertex{
		v:    v,
		conn: make([]*Vertex, 0, 4),
		n:    0,
	}
}

func solve(filename string) {
	fmt.Println(filename)
	result1, result2 := process(readInput(filename))
	fmt.Printf("Solved: %v and %v\n\n", result1, result2)
}

func buildLayout(root *Vertex, firstIsRight bool) Layout {
	newRoots := make([]*Vertex, 0, 100)
	out := make(map[int]Point)
	out[root.v] = Point{0, 0}
	newRoots = append(newRoots, root)
	pv := root.conn[0]
	if !firstIsRight {
		pv = root.conn[1]
	}
	pLeft := root
	out[pv.v] = Point{1, 0}
	newRoots = append(newRoots, pv)
	x := 1
	y := 0
	for pv.n > 2 {
		for _, pNext := range pv.conn {
			if pNext.n < 4 && pNext != pLeft {
				pLeft = pv
				pv = pNext
				break
			}
		}
		x += 1
		out[pv.v] = Point{x, y}
		newRoots = append(newRoots, pv)
	}
	size := x
	// add rows one by one
	for y < size {
		x = 0
		y += 1
		roots := slices.Clone(newRoots)
		newRoots = make([]*Vertex, 0, size)
		for _, pv := range roots {
			for _, pNext := range pv.conn {
				if _, ok := out[pNext.v]; !ok {
					out[pNext.v] = Point{x, y}
					x += 1
					newRoots = append(newRoots, pNext)
					break
				}
			}
		}
	}
	return out
}

func processLevel(level []*Vertex, visited map[int]bool) []*Vertex {
	nextlevel := make([]*Vertex, 0, len(level))
	for _, v := range level {
		for _, node := range v.conn {
			if _, ok := visited[node.v]; ok == false {
				visited[node.v] = true
				nextlevel = append(nextlevel, node)
			}
		}
	}
	return nextlevel
}

func process(graph []Edge) (int64, string) {
	total := int64(0)
	sCrd := ""
	// connect the dots
	mp := make(map[int]*Vertex)

	for _, e := range graph {
		v1, ok := mp[e.n1]
		if v1 == nil || !ok {
			v1 = MakeVertex(e.n1)
			mp[e.n1] = v1
		}
		v2, ok := mp[e.n2]
		if v2 == nil || !ok {
			v2 = MakeVertex(e.n2)
			mp[e.n2] = v2
		}
		Connect(v1, v2)
	}
	visited := make(map[int]bool)
	// save for part2
	rootNodes := make([]*Vertex, 0, 4)
	level := make([]*Vertex, 0, len(mp))
	for _, v := range mp {
		if v.n < 4 {
			visited[v.v] = true
			level = append(level, v)
			if v.n == 2 {
				rootNodes = append(rootNodes, v)
			}
		}
	}
	for {
		level = processLevel(level, visited)
		if len(level) == 1 {
			break
		}
	}
	total = int64(level[0].v)

	// part 2
	for _, node := range rootNodes {
		layout1 := buildLayout(node, true)
		if ok, pt := CheckLayout(layout1, len(mp) == 9); ok {
			return total, fmt.Sprintf("%d,%d", pt.x, pt.y)
		}

		layout2 := buildLayout(node, false)
		if ok, pt := CheckLayout(layout2, len(mp) == 9); ok {
			return total, fmt.Sprintf("%d,%d", pt.x, pt.y)
		}
	}

	return total, sCrd
}

func GetCoords(isTest bool) (Point, Point, Point) {
	if isTest {
		return Point{11, 20}, Point{10, 22}, Point{12, 20}
	}
	return Point{47, 30}, Point{29, 59}, Point{56, 35}
}

func CheckLayout(layout Layout, isTest bool) (bool, Point) {
	p1, p2, p3 := GetCoords(isTest)
	dx21 := p2.x - p1.x
	dx31 := p3.x - p1.x
	dy21 := p2.y - p1.y
	dy31 := p3.y - p1.y

	pt1 := layout[1]
	pt2 := layout[2]
	pt3 := layout[3]
	if pt2.x-pt1.x == dx21 && pt2.y-pt1.y == dy21 && pt3.x-pt1.x == dx31 && pt3.y-pt1.y == dy31 {
		poi := 2026
		if isTest {
			poi = 6
		}
		p := layout[poi]
		crd := Point{p.x + p1.x - pt1.x, p.y + p1.y - pt1.y}
		return true, crd
	}
	return false, Point{0, 0}
}

func readInput(filename string) []Edge {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	out := make([]Edge, 0)
	for scanner.Scan() {
		before, after, _ := strings.Cut(scanner.Text(), "-")
		n1, _ := strconv.ParseInt(before, 10, 64)
		for _, s := range strings.Split(after, ",") {
			n2, _ := strconv.ParseInt(s, 10, 64)
			out = append(out, Edge{n1: int(n1), n2: int(n2)})
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	_ = file.Close()

	return out
}
