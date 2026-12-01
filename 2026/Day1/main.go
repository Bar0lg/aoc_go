package main

import (
	_ "embed"
	"fmt"
	"sort"
	//"slices"
)

//go:embed test.txt
var inputDay string

func parser() []int {
	return num_lines(inputDay)

}

func parts(ids []int) {
	dict := make(map[int]int, 0)
	for _, v := range ids {
		dict[v]++
	}
	allVals := make([]kv, 0)
	for k, v := range dict {
		allVals = append(allVals, kv{v, k})
	}
	sort.Slice(allVals, func(i int, j int) bool { return allVals[i].Key < allVals[j].Key })
	N := len(allVals)
	fmt.Println("Part1:", allVals[N-1].Val*allVals[N-2].Val*allVals[N-3].Val)
	fmt.Println("Part2:", allVals[0].Val*allVals[1].Val*allVals[2].Val)
}

func main() {
	parts(parser())
}
