package main

import "fmt"

func main() {
	var input = []int{1, 2, 3, 4, 5}
	var target = 7
	var seen = make([]bool, 100)
	var result = make([][]int, 0)

	for _, val := range input {
		if seen[target-val] {
			result = append(result, []int{target - val, val})
		} else {
			seen[val] = true
		}
	}

	fmt.Println(result)
}
