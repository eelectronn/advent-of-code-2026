package solver

import "fmt"

type day02 struct{}

func (d *day02) positiveMod(a, b int) int {
	return ((a % b) + b) % b
}

func (d *day02) SolvePartOne(input []byte) string {
	s := "roygbv"
	l := len(s)
	seq := make(map[rune]int)
	for i, r := range s {
		seq[r] = i
	}

	i := seq['r']
	answer := 0

	for _, r := range string(input) {
		newI := seq[r]
		step := d.positiveMod(newI-i, l)
		if step == 0 {
			step = l
		}
		answer += step
		i = newI
	}

	return fmt.Sprintf("%v", answer)
}

func (d *day02) SolvePartTwo(input []byte) string {
	// s := "roygbv"
	maxDistOrder := "rvbgyo"

	freq := make(map[rune]int)
	for _, r := range string(input) {
		freq[r] += 1
	}

	updatedInput := make([]byte, 0, len(input))
	for _, r := range maxDistOrder {
		for range freq[r] {
			updatedInput = append(updatedInput, byte(r))
		}
	}

	return d.SolvePartOne(updatedInput)
}
