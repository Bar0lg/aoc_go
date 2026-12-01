package main

import (
	"strconv"
	"strings"
)

type kv struct {
	Key int
	Val int
}

//func(i int, j int) bool { return allVals[i].Key < allVals[j].Key

func abs(x int) int {
	if x > 0 {
		return x
	}
	return -x
}

func per_line(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}

func num_lines(s string) []int {
	res1 := make([]int, 0)
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for _, v := range lines {
		in, _ := strconv.Atoi(v)
		res1 = append(res1, in)
	}
	return res1

}
