package solver

import (
	"bytes"
	"fmt"
)

type pair struct {
	i, j int
}

type day03 struct{}

func (d *day03) SolvePartOne(input []byte) string {
	iLen := 0
	trees := make([][]int, 0)
	treesMap := make(map[pair]struct{})
	for i, line := range bytes.Split(input, []byte("\n")) {
		if len(line) > 0 {
			trees = append(trees, make([]int, 0))
			for j, c := range line {
				if c == '#' {
					trees[i] = append(trees[i], j)
					treesMap[pair{i, j}] = struct{}{}
				}
			}
			iLen += 1
		}
	}

	answer := 0

	for i, line := range trees {
		for x, j1 := range line {
			for _, j2 := range line[x+1:] {
				diff := j2 - j1
				iD := i + diff
				_, iDj1 := treesMap[pair{iD, j1}]
				_, iDj2 := treesMap[pair{iD, j2}]
				if iDj1 && iDj2 {
					answer += 1
				}
			}
		}
	}

	return fmt.Sprintf("%v", answer)
}

func (d *day03) SolvePartTwo(input []byte) string {
	iLen := 0
	trees := make(map[pair]struct{})
	for i, line := range bytes.Split(input, []byte("\n")) {
		if len(line) > 0 {
			for j, c := range line {
				if c == '#' {
					trees[pair{i, j}] = struct{}{}
				}
			}
			iLen += 1
		}
	}

	answer := 0
	for p1 := range trees {
		for p2 := range trees {
			if p2.i < p1.i || p2.j <= p1.j {
				continue
			}
			iDiff := p2.i - p1.i
			jDiff := p2.j - p1.j
			p3 := pair{p2.i + jDiff, p2.j - iDiff}
			p4 := pair{p1.i + jDiff, p1.j - iDiff}
			_, p3Exist := trees[p3]
			_, p4Exist := trees[p4]
			if p3Exist && p4Exist {
				answer += 1
			}
		}
	}

	return fmt.Sprintf("%v", answer)
}
