package main

import "fmt"

var memo = make(map[string]int)

func getKey(x, y, z int) string {
	return fmt.Sprintf("%d,%d,%d", x, y, z)
}

func tak(x, y, z int) int {
	key := getKey(x, y, z)
	if val, ok := memo[key]; ok {
		return val
	}

	var result int
	if x <= y {
		result = z
	} else {
		result = tak(
			tak(x-1, y, z),
			tak(y-1, z, x),
			tak(z-1, x, y),
		)
	}
	memo[key] = result
	return result
}

func main() {
	fmt.Println(tak(12, 6, 0))
}
