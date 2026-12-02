package solver

import (
	"bytes"
	"fmt"
	"slices"
	"strconv"
)

type day01 struct{}

func (d *day01) SolvePartOne(input []byte) string {
	lines := bytes.Split(input, []byte("\n"))
	freq := make(map[int]int)
	for _, line := range lines {
		if len(line) > 0 {
			n, _ := strconv.Atoi(string(line))
			freq[n] = freq[n] + 1
		}
	}

	invFreq := make(map[int][]int)
	freqVals := make([]int, 0, len(freq))
	for n, f := range freq {
		invFreq[f] = append(invFreq[f], n)
		if len(invFreq[f]) == 1 {
			freqVals = append(freqVals, f)
		}
	}

	slices.SortFunc(freqVals, func(a, b int) int {
		return b - a
	})

	fmt.Println(freqVals)

	answer := 1
	firstThree := 0
	for _, f := range freqVals {
		for _, n := range invFreq[f] {
			answer *= n
			firstThree += 1
			if firstThree == 3 {
				return fmt.Sprintf("%v", answer)
			}
		}
	}

	return fmt.Sprintf("%v", answer)
}

func (d *day01) SolvePartTwo(input []byte) string {
	lines := bytes.Split(input, []byte("\n"))
	freq := make(map[int]int)
	for _, line := range lines {
		if len(line) > 0 {
			n, _ := strconv.Atoi(string(line))
			freq[n] = freq[n] + 1
		}
	}

	invFreq := make(map[int][]int)
	freqVals := make([]int, 0, len(freq))
	for n, f := range freq {
		invFreq[f] = append(invFreq[f], n)
		if len(invFreq[f]) == 1 {
			freqVals = append(freqVals, f)
		}
	}

	slices.SortFunc(freqVals, func(a, b int) int {
		return a - b
	})

	fmt.Println(freqVals)

	answer := int64(1)
	firstThree := 0
	for _, f := range freqVals {
		for _, n := range invFreq[f] {
			answer *= int64(n)
			firstThree += 1
			if firstThree == 3 {
				return fmt.Sprintf("%v", answer)
			}
		}
	}

	return fmt.Sprintf("%v", answer)
}
