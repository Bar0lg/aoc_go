package main

import (
	_ "embed"
	"fmt"

	//"slices"
	"strings"
)

//go:embed input.txt
var inputDay string

func parser() string {
	return strings.TrimRight(inputDay, "\n")

}

const (
	RED = 0
	OR  = 1
	YE  = 2
	GR  = 3
	BL  = 4
	VI  = 5
)

func to_num(b byte) int {
	switch b {
	case 'r':
		return RED
	case 'o':
		return OR
	case 'y':
		return YE
	case 'g':
		return GR
	case 'b':
		return BL
	case 'v':
		return VI
	}
	return 0
}

func part1(s string) int {
	res := 0
	i := 0
	N := len(s)
	state := 0
	next := 0
	for i < N {
		next = to_num(s[i])
		if next <= state {
			res += 6 - abs(next-state)
		} else {
			res += abs(next - state)
		}
		state = next
		i++
	}
	return res
}

func part2(s string) int {
	return 0
}

func main() {
	fmt.Println(parser())
	fmt.Println("Part1:", part1(parser()))
	fmt.Println("Part2:", part2())
}
