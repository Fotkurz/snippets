package problemone

import (
	"slices"
	"strconv"
	"strings"
)

/*
https://adventofcode.com/2026/day/1

In this list, the three most common IDs are 76, 57, and 43. Surely, these are the IDs for the gizmos, contraptions, and apparatuses! (Multiplying these IDs together gives 186276.)

Analyze your list of IDs. What do you get if you multiply together the three IDs which appear most often?
*/

func Execute(input string) (int, error) {
	lines := strings.Split(input, "\n")

	ids := []string{}
	totals := make(map[string]int)
	for _, line := range lines {
		if _, ok := totals[line]; !ok {
			ids = append(ids, line)
		}
		totals[line]++
	}

	fn := func(a, b string) int {
		if totals[a] > totals[b] {
			return 1
		}
		return -1
	}

	top3 := []int{}
	for i := 0; i < 3; i++ {
		t := slices.MaxFunc(ids, fn)
		delete(totals, t)
		if pos := slices.Index(ids, t); pos != -1 {
			ids = slices.Delete(ids, pos, pos+1)
		}
		tvalue, _ := strconv.Atoi(t)
		top3 = append(top3, tvalue)
	}

	res := 1
	for _, t := range top3 {
		res *= t
	}
	return res, nil
}
