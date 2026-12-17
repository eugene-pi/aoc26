package main

import (
	"bufio"
	"fmt"
	"math"
	"strings"

	"github.com/eugene-pi/aoc26/input"
	"gonum.org/v1/gonum/mat"
)

type Eq struct {
	coef   map[string]float64
	rx, ry float64
}

func readInputAsEq(filename string) []Eq {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	out := make([]Eq, 0, 1000)
	x, y := 0, 0
	for scanner.Scan() {
		eq := Eq{
			coef: make(map[string]float64),
		}
		ss := strings.Split(scanner.Text(), " ")

		if ss[2] == "at" {
			eq.coef[ss[0]] = 1
			fmt.Sscanf(ss[3], "%d,%d", &x, &y)
			eq.rx = float64(x)
			eq.ry = float64(y)
		} else if ss[2] == "between" {
			eq.coef[ss[0]] = 2
			eq.coef[ss[3]] = -1
			eq.coef[ss[5]] = -1
		} else {
			eq.coef[ss[0]] = 1
			eq.coef[ss[4]] = -1
			fmt.Sscanf(ss[2], "%d,%d", &x, &y)
			eq.rx = float64(x)
			eq.ry = float64(y)
		}
		out = append(out, eq)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	_ = file.Close()

	return out
}

func buildMatrices(eqs []Eq) (a, b *mat.Dense, idx map[string]int) {
	idx = map[string]int{}
	for _, e := range eqs {
		for name := range e.coef {
			if _, ok := idx[name]; !ok {
				idx[name] = len(idx)
			}
		}
	}
	a = mat.NewDense(len(eqs), len(idx), nil) // all zeros
	b = mat.NewDense(len(eqs), 2, nil)
	for i, e := range eqs {
		for name, k := range e.coef {
			a.Set(i, idx[name], k)
		}
		b.Set(i, 0, e.rx)
		b.Set(i, 1, e.ry)
	}
	return
}

func solvePoint(eqs []Eq, target string) (int, int) {
	a, b, idx := buildMatrices(eqs)

	var svd mat.SVD
	if !svd.Factorize(a, mat.SVDFull) {
		panic("SVD factorization failed")
	}
	rank := svd.Rank(1e-9)

	var sol mat.Dense // n×2: row = point, col 0 = x, col 1 = y
	svd.SolveTo(&sol, b, rank)

	c, ok := idx[target]
	if !ok {
		panic("unknown point " + target)
	}

	var v mat.Dense
	svd.VTo(&v)
	_, n := a.Dims()
	for j := rank; j < n; j++ {
		if math.Abs(v.At(c, j)) > 1e-6 {
			panic(target + " is not determined by the input")
		}
	}

	return int(math.Round(sol.At(c, 0))), int(math.Round(sol.At(c, 1)))
}
