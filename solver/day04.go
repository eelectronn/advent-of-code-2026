package solver

import (
	"bytes"
	"fmt"
	"strings"
)

type day04 struct{}

func (d *day04) SolvePartOne(input []byte) string {
	answer := 0
	for _, line := range strings.Split(string(input), "\n") {
		if len(line) == 0 {
			continue
		}
	length:
		for l := 1; l <= len(line); l += 1 {
			for i := range l {
				r := '?'
				for j := i; j < len(line); j += l {
					c := rune(line[j])
					if c == '?' {
						continue
					}
					if r == '?' {
						r = c
					} else if r != c {
						continue length
					}
				}
			}
			answer += l
			break
		}

	}
	return fmt.Sprintf("%v", answer)
}

func (d *day04) SolvePartTwo(input []byte) string {
	input = bytes.Replace(input, []byte("\n"), []byte(""), -1)
	return d.SolvePartOne(input)
}
