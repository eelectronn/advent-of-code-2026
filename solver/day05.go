package solver

import (
	"fmt"
	"strconv"
	"strings"
)

type day05 struct{}

type operation int64

const (
	Append operation = iota
	Multiply
	Divide
	Change
	Oct
	Bksp
)

type button struct {
	op operation
	o1 int
	o2 int
}

func (d *day05) parseInput(input []byte) []button {
	inputStr := string(input)
	btnsRaw := strings.Split(strings.Replace(inputStr, "\n", "", -1), " ")
	btns := make([]button, 0, len(btnsRaw))
	for _, btnRaw := range btnsRaw {
		if strings.Contains(btnRaw, "oct") {
			btns = append(btns, button{op: Oct})
		} else if strings.Contains(btnRaw, "bksp") {
			btns = append(btns, button{op: Bksp})
		} else if strings.Contains(btnRaw, "*") {
			numRaw := btnRaw[2 : len(btnRaw)-1]
			num, _ := strconv.Atoi(numRaw)
			btns = append(btns, button{
				op: Multiply,
				o1: num,
			})
		} else if strings.Contains(btnRaw, "/") {
			numRaw := btnRaw[2 : len(btnRaw)-1]
			num, _ := strconv.Atoi(numRaw)
			btns = append(btns, button{
				op: Divide,
				o1: num,
			})
		} else if strings.Contains(btnRaw, "->") {
			num1Raw, num2Raw, _ := strings.Cut(btnRaw, "->")
			num1, _ := strconv.Atoi(num1Raw[1:])
			num2, _ := strconv.Atoi(num2Raw[:len(num2Raw)-1])
			btns = append(btns, button{
				op: Change,
				o1: num1,
				o2: num2,
			})
		} else {
			num1, _ := strconv.Atoi(btnRaw[1 : len(btnRaw)-1])
			btns = append(btns, button{
				op: Append,
				o1: num1,
			})
		}
	}
	return btns
}

func (d *day05) SolvePartOne(input []byte) string {
	allNums := map[int]struct{}{
		0: {},
	}
	curr := map[int]struct{}{
		0: {},
	}
	btns := d.parseInput(input)
	for range 3 {
		next := make(map[int]struct{})
		for c := range curr {
			for _, btn := range btns {
				switch btn.op {
				case Append:
					{
						next[c*10+btn.o1] = struct{}{}
					}
				case Multiply:
					{
						next[c*btn.o1] = struct{}{}
					}
				case Divide:
					{
						next[c/btn.o1] = struct{}{}
					}
				case Change:
					{
						cStr := fmt.Sprintf("%v", c)
						cChange := strings.Replace(
							cStr,
							fmt.Sprintf("%v", btn.o1),
							fmt.Sprintf("%v", btn.o2),
							-1,
						)
						result, _ := strconv.Atoi(cChange)
						next[result] = struct{}{}
					}
				case Oct:
					{
						cChange := strconv.FormatInt(int64(c), 8)
						result, _ := strconv.Atoi(cChange)
						next[result] = struct{}{}
					}
				case Bksp:
					{
						next[c/10] = struct{}{}
					}
				}
			}
		}
		for c := range next {
			allNums[c] = struct{}{}
		}
		curr = next
	}
	answer := 0
	for n := range allNums {
		answer += n
	}
	return fmt.Sprintf("%v", answer)
}

func (d *day05) SolvePartTwo(input []byte) string {
	allNums := map[int]struct{}{
		0: {},
	}
	curr := map[int]struct{}{
		0: {},
	}
	btns := d.parseInput(input)
	seen := make(map[int]struct{})
	for len(curr) > 0 {
		next := make(map[int]struct{})
		for c := range curr {
			if _, saw := seen[c]; saw {
				continue
			}
			seen[c] = struct{}{}
			for _, btn := range btns {
				switch btn.op {
				case Append:
					{
						result := c*10 + btn.o1
						if result > 9999 {
							result = c
						}
						next[result] = struct{}{}
					}
				case Multiply:
					{
						result := c * btn.o1
						if result > 9999 {
							result = c
						}
						next[result] = struct{}{}
					}
				case Divide:
					{
						result := c / btn.o1
						if result > 9999 {
							result = c
						}
						next[result] = struct{}{}
					}
				case Change:
					{
						cStr := fmt.Sprintf("%v", c)
						cChange := strings.Replace(
							cStr,
							fmt.Sprintf("%v", btn.o1),
							fmt.Sprintf("%v", btn.o2),
							-1,
						)
						result, _ := strconv.Atoi(cChange)
						if result > 9999 {
							result = c
						}
						next[result] = struct{}{}
					}
				case Oct:
					{
						cChange := strconv.FormatInt(int64(c), 8)
						result, _ := strconv.Atoi(cChange)
						if result > 9999 {
							result = c
						}
						next[result] = struct{}{}
					}
				case Bksp:
					{
						result := c / 10
						if result > 9999 {
							result = c
						}
						next[result] = struct{}{}
					}
				}
			}
		}
		for c := range next {
			allNums[c] = struct{}{}
		}
		curr = next
	}
	answer := 0
	for n := range allNums {
		answer += n
	}
	return fmt.Sprintf("%v", answer)
}
