package main

import "fmt"

func main() {
	var s float64
	fmt.Scan(&s)

	sum := 0.0
	step := 0
	length := 2.0

	for sum < s {
		sum += length
		length *= 0.98
		step++
	}

	fmt.Print(step)
}
