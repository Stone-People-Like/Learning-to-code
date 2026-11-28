package main

import "fmt"

func main() {
	var s int
	fmt.Scan(&s)

	sum := 0
	for j := 1; j <= s; j++ { //最外层的次数累加
		for i := 1; i <= j; i++ { // 计算一个阶乘
			sum += i
		}

		fmt.Println(sum)
	}
}
