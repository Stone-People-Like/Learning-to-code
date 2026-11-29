package main

import "fmt"

func main() {
	var n int
	fmt.Scan(&n)

	var a, b int64 = 0, 1 // a = F_0, b = F_1

	// 如果 n == 0，直接输出 0.00
	if n == 0 {
		fmt.Printf("%.2f\n", 0.0)
		return
	}

	// 递推 n-1 次，让 b 变成 F_n
	for i := 1; i < n; i++ {
		a, b = b, a+b
	}

	fmt.Printf("%.2f\n", float64(b))
}
