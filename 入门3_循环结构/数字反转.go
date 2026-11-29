package main // 声明主包，表示这是可执行程序

import ( // 导入需要用到的包
	"fmt"     // 用于输入输出，例如 fmt.Scan、fmt.Print、fmt.Println
	"strconv" // 用于字符串和整数之间的转换，例如 strconv.Atoi
)

func main() { // 主函数，程序从这里开始执行
	var s string          // 声明一个字符串变量 s，用来保存输入内容
	fmt.Scan(&s)          // 从标准输入读取一个字符串，保存到 s 中；遇到空白会停止读取

	neg := s[0] == '-'    // 判断 s 的第一个字符是不是负号 '-'，结果保存到布尔变量 neg
	fmt.Print(neg)        // 调试输出：打印 neg 的值，也就是 true 或 false，并且不换行

	if neg {              // 如果 neg 为 true，说明输入是负数
		s = s[1:]         // 去掉字符串的第一个字符，也就是去掉负号，只保留数字部分
	}                     // if 语句结束

	r := []rune(s)        // 把字符串 s 转成 rune 切片 r，方便后面按字符反转

	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 { // 双指针反转切片：i 从左边开始，j 从右边开始
		r[i], r[j] = r[j], r[i] // 交换左右两个字符，实现反转
	}                     // for 循环结束，此时 r 中的字符顺序已经反转

	n, _ := strconv.Atoi(string(r)) // 把反转后的 rune 切片转回字符串，再转成整数；_ 表示忽略错误
	// 例如 "021" 转成整数后会变成 21，前导零被自动去掉

	if neg && n != 0 {    // 如果原来是负数，并且反转后的结果不是 0
		n = -n            // 把结果变成负数，恢复原来的负号
	}                     // if 语句结束

	fmt.Println(n)        // 输出最终整数 n，并换行
}                         // main 函数结束
