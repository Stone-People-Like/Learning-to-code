package main

import (
	f "fmt"
	"sort"
	"strconv"
)

func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func main() {
	var a, b int
	f.Scan(&a, &b)

	var pals []int

	// 枚举回文数的前半部分
	for i := 1; i <= 9999; i++ {
		s := strconv.Itoa(i)

		// 奇数位回文：i + reverse(i去掉最后一位)
		p1, _ := strconv.Atoi(s + reverse(s[:len(s)-1]))
		pals = append(pals, p1)

		// 偶数位回文：i + reverse(i)
		p2, _ := strconv.Atoi(s + reverse(s))
		pals = append(pals, p2)
	}

	// 从小到大排序
	sort.Ints(pals)

	// 判断是否在区间内，并且是质数
	for _, p := range pals {
		if p >= a && p <= b && isPrime(p) {
			f.Println(p)
		}
	}
}
