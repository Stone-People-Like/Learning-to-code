package main

import "fmt"

func main() {

	var n int
	fmt.Scan(&n)

	//外层循环开始判断
	sum :=0 //统计质数累加结果
	onceTimes :=0 //统计总共加了几个质数
	for j := 2; sum < n; j++ {
	//单个数字判断是否为质数流程
		flag := 0
		for i := 2; i*i <= j; i++ {
			if j%i==0 {
				flag =1
				break
			}
		}

		if flag ==0{
			if sum+j > n {
				break // 再加就超重了，停止
			}
			fmt.Println(j)
			sum += j
			onceTimes++
		}
	}
	fmt.Print(onceTimes)
	
}
