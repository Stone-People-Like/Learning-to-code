package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	num_list := make([]int, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&num_list[i])
	}

	min := num_list[0]
	max := num_list[0]
	for _, v := range num_list {
		if min > v {
			min = v
		}
		if max < v {
			max = v
		}
	}
	fmt.Print(max - min)
}
