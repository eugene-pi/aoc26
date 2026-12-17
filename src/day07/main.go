package main

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/eugene-pi/aoc26/input"
)

func main() {
	solve("day07-small")
	solve("day07")
	x, y := solvePoint(readInputAsEq("day07"), "X")
	fmt.Printf("%d,%d", x, y)
}

const invalidCrd = 1000000
const (
	StInactive uint8 = iota
	StInChain
	StValid
)

type Layout map[string]*Location

type Depends interface {
	Calc() (int, int)
	Load(mp Layout) bool
	Rename(renames map[string]string)
}

type Location struct {
	x, y  int
	name  string
	deps  []Depends
	state uint8
}

func NewLocation(name string) *Location {
	return &Location{
		name:  name,
		x:     invalidCrd,
		y:     invalidCrd,
		state: StInactive,
		deps:  make([]Depends, 0),
	}
}

func (l *Location) Calc() (int, int) {
	if l.state != StValid {
		panic("calc on unresolved location " + l.name)
	}
	return l.x, l.y
}

func (l *Location) Load(mp Layout) bool {
	if l.state == StValid {
		return true
	} else if l.state == StInChain {
		return false //cycle dep detected
	}
	if l.x != invalidCrd && l.y != invalidCrd {
		l.state = StValid
		fmt.Println(l.name + " loaded")
		return true
	}
	l.state = StInChain
	for _, dep := range l.deps {
		if dep.Load(mp) {
			l.x, l.y = dep.Calc()
			l.state = StValid
			return true
		}
	}
	l.state = StInactive
	return false
}

func (l *Location) Rename(renames map[string]string) {
	l.name = GetName(l.name, renames)
	for _, dep := range l.deps {
		dep.Rename(renames)
	}

}

type OffsetDep struct {
	dx, dy int
	off    string
	pOff   *Location
}

func (o *OffsetDep) Calc() (int, int) {
	if o.pOff != nil {
		x, y := o.pOff.Calc()
		return x + o.dx, y + o.dy
	}
	return 0, 0
}

func (o *OffsetDep) Load(mp Layout) bool {
	o.pOff = mp[o.off]
	if o.pOff != nil {
		return o.pOff.Load(mp)
	}
	return false
}

func (o *OffsetDep) Rename(renames map[string]string) {
	o.off = GetName(o.off, renames)
}

type BetweenDep struct {
	left          string
	right         string
	pLeft, pRight *Location
}

func (b *BetweenDep) Calc() (int, int) {
	if b.pLeft != nil && b.pRight != nil {
		x1, y1 := b.pLeft.Calc()
		x2, y2 := b.pRight.Calc()
		return (x1 + x2) / 2, (y1 + y2) / 2
	}
	return 0, 0
}

func (b *BetweenDep) Load(mp Layout) bool {
	b.pLeft = mp[b.left]
	b.pRight = mp[b.right]
	if b.pLeft != nil && b.pRight != nil {
		return b.pLeft.Load(mp) && b.pRight.Load(mp)
	}
	return false
}

func (b *BetweenDep) Rename(renames map[string]string) {
	b.left = GetName(b.left, renames)
	b.right = GetName(b.right, renames)
}

type ReflectDep struct {
	center, other   string
	pCenter, pOther *Location
}

func (r *ReflectDep) Load(mp Layout) bool {
	r.pCenter, r.pOther = mp[r.center], mp[r.other]
	return r.pCenter != nil && r.pOther != nil &&
		r.pCenter.Load(mp) && r.pOther.Load(mp)
}

func (r *ReflectDep) Calc() (int, int) {
	cx, cy := r.pCenter.Calc()
	ox, oy := r.pOther.Calc()
	return 2*cx - ox, 2*cy - oy
}

func (r *ReflectDep) Rename(rn map[string]string) {
	r.center = GetName(r.center, rn)
	r.other = GetName(r.other, rn)
}

func GetName(name string, renames map[string]string) string {
	if newName, ok := renames[name]; ok {
		return GetName(newName, renames)
	}
	return name
}

func readInput(filename string) Layout {
	file, _ := input.FS.Open(filename)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	out := make(map[string]*Location)
	// betweens stores A is between B and C in form B+C=>A
	betweens := make(map[string]string)
	renames := make(map[string]string)
	for scanner.Scan() {
		ss := strings.Split(scanner.Text(), " ")
		name := GetName(ss[0], renames)
		pLoc, ok := out[name]
		if !ok || pLoc == nil {
			pLoc = NewLocation(name)
			out[name] = pLoc
		}

		if ss[2] == "at" {
			fmt.Sscanf(ss[3], "%d,%d", &pLoc.x, &pLoc.y)
		} else if ss[2] == "between" {
			s1 := GetName(ss[3], renames)
			s2 := GetName(ss[5], renames)
			dep := BetweenDep{
				left:  min(s1, s2),
				right: max(s1, s2),
			}
			keyBetween := dep.left + "+" + dep.right
			if existing, ok := betweens[keyBetween]; ok {
				existing = GetName(existing, renames)
				if existing != name {
					renames[name] = existing
					pExisting := out[existing]
					pExisting.deps = append(pExisting.deps, pLoc.deps...)
					if pLoc.x != invalidCrd {
						pExisting.x, pExisting.y = pLoc.x, pLoc.y
					}
					delete(out, name)
				}
			} else {
				betweens[keyBetween] = pLoc.name
				pLoc.deps = append(pLoc.deps, &dep)
				// create reflect deps
				p1, ok := out[s1]
				if !ok || p1 == nil {
					p1 = NewLocation(s1)
					out[s1] = p1
				}
				p1.deps = append(p1.deps, &ReflectDep{center: name, other: s2})
				p2, ok := out[s2]
				if !ok || p2 == nil {
					p2 = NewLocation(s2)
					out[s2] = p2
				}
				p2.deps = append(p2.deps, &ReflectDep{center: name, other: s1})
			}
		} else {
			off := GetName(ss[4], renames)

			dep := OffsetDep{
				off: off,
			}
			fmt.Sscanf(ss[2], "%d,%d", &dep.dx, &dep.dy)
			pLoc.deps = append(pLoc.deps, &dep)
			pReverseLoc, ok := out[off]
			if !ok || pReverseLoc == nil {
				pReverseLoc = NewLocation(off)
				out[off] = pReverseLoc
			}
			ReverseDep := OffsetDep{
				off: name,
				dx:  dep.dx * -1,
				dy:  dep.dy * -1,
			}
			pReverseLoc.deps = append(pReverseLoc.deps, &ReverseDep)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	_ = file.Close()

	for _, l := range out {
		l.Rename(renames)
	}
	return out
}

func solve(filename string) {
	fmt.Println(filename)
	result := process(readInput(filename))
	fmt.Printf("Solved: %v\n\n", result)
}

func process(layout Layout) string {
	location := layout["SHOVEL"]
	location.Load(layout)
	location.Calc()
	return fmt.Sprintf("%v,%v", location.x, location.y)
}
