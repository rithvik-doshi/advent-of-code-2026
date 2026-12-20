package days

import (
	"aoc2026/input"
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func getExample() string {
	return `57
	57
	55
	57
	76
	78
	57
	45
	43
	78
	43
	76
	43
	78
	57
	45
	57
	76
	43
	43
	76`
}

func Deserialize(example bool) []int {
	var text string
	if example {
		text = getExample()
	} else {
		text = input.Input(2026, 1)
	}
	textList := strings.Split(text, "\n")
	var out []int
	for i := range textList {
		if textList[i] != "" {
			textList[i] = strings.TrimSpace(textList[i])
			elem, err := strconv.Atoi(textList[i])
			if err != nil {
				panic(err)
			}
			out = append(out, elem)
		}
	}
	// fmt.Println(out)
	return out
}

func DayOne(example bool, asc bool) int {
	input := Deserialize(example)

	// we aim to get the three most common ids from the list, then multiply that and return that information.
	// In order to do that, we should create a counter data structure.

	counter := make(map[int]int)
	for _, val := range input {
		counter[val]++
	}

	sortedKeys := slices.SortedFunc(maps.Keys(counter), func(a, b int) int {
		if asc {
			return cmp.Compare(counter[a], counter[b])
		} else {
			return cmp.Compare(counter[b], counter[a])
		}
	})[:3]

	product := 1
	for _, elem := range sortedKeys {
		product *= elem
	}
	return product
}
