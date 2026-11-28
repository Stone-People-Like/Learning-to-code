package main

import "fmt"

func main() {
	var heights [10]int

	for i := 0; i < 10; i++ {
		fmt.Scan(&heights[i])
	}

	var reach int
	fmt.Scan(&reach)

	count := 0
	for _, h := range heights {
		if h <= reach+30 {
			count++
		}
	}

	fmt.Println(count)
}
