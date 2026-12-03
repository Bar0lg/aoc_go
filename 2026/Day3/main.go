package main

import (
	_ "embed"
	"fmt"
	//"slices"
)

//go:embed input.txt
var inputDay string

func parser() [][]byte {
	res := make([][]byte, 0)
	tmp := per_line(inputDay)
	for _, v := range tmp {
		res = append(res, []byte(v))
	}
	return res
}

func part1(tab [][]byte) int {
	N_I := len(tab)
	N_J := len(tab[0])
	i := 0
	j := 0
	res := 0
	for true {
		if tab[i][j] == '#' {
			diag := 1
			for true {
				if i+diag >= N_I || j+diag >= N_J {
					break
				}
				if tab[i+diag][j+diag] == '#' {
					if tab[i][j+diag] == '#' && tab[i+diag][j] == '#' {
						res++
					}
				}

				diag++

			}
		}
		i++
		if i >= N_I {
			i = 0
			j++
		}
		if j >= N_J {
			break
		}
	}
	return res
}

func part2(tab [][]byte) int {
	N_I := len(tab)
	N_J := len(tab[0])
	i := 0
	j := 0
	res := 0
	for true {
		if tab[i][j] == '#' {
			diag_i := 0
			diag_j := 0
			for true {
				if diag_i >= N_I || diag_j >= N_J {
					break
				}
				if diag_i == i && diag_j == j {
					diag_j++
					if diag_j >= N_J {
						diag_j = 0
						diag_i++
					}
					if diag_i >= N_I {
						break
					}
					continue
				}
				if tab[diag_i][diag_j] == '#' {
					diff_i := diag_i - i
					diff_j := diag_j - j
					if i+diff_j < N_I && j-diff_i < N_J && i+diff_j >= 0 && j-diff_i >= 0 {
						if tab[i+diff_j][j-diff_i] == '#' {
							if i+diff_j+diff_i < N_I && j-diff_i+diff_j < N_J && i+diff_j+diff_i >= 0 && j-diff_i+diff_j >= 0 {
								if tab[i+diff_j+diff_i][j-diff_i+diff_j] == '#' {
									res++
								}
							}
						}
					}

				}

				diag_j++
				if diag_j >= N_J {
					diag_j = 0
					diag_i++
				}
				if diag_i >= N_I {
					break
				}

			}
		}
		j++
		if j >= N_J {
			j = 0
			i++
		}
		if i >= N_I {
			break
		}
	}
	return res / 4
}

func main() {
	fmt.Println(parser())
	fmt.Println("Part1:", part1(parser()))
	fmt.Println("Part2:", part2(parser()))
}
