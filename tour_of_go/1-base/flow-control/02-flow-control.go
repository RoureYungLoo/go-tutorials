package main

import (
	"fmt"
	"math"
	"runtime"
	"time"
)

func main() {
	// test_for()
	// test_while()
	// test_unlimited_loop()
	// test_if()
	// test_switch()
	// test_newton(83235423)
	// defer test_defer(1)
	// defer test_defer(2)
	// defer test_defer(3)

	defer test_sum(5)

	println("===done==")

}

/*
go 循环结构: for 循环
*/
func test_for() {
	sum := 0
	// for [循环变量初始化];循环条件;[循环变量增加]，循环变量作用域为for语句
	for i := 0; i < 10; i++ {
		sum += i
	}
	println(sum)

	// sum = 1
	// for ; sum < 100 ; { // 省略循环变量初始化和循环变量增加语句
	// sum += sum
	// }
	// println(sum)

	for sum < 100 { //while语句
		sum += sum
	}
	println(sum)
}
func test_while() { //while语句
	sum := 1
	for sum < 500 {
		sum += sum
	}
	println(sum)
}

func test_unlimited_loop() {
	// 无限循环
	for {
		println(1)
	}
}

func test_if() {

	println(sqrt(2))
	println(sqrt(-4))

	println(pow(3, 2, 10))
	println(pow(3, 3, 20))

	x := 5
	if x == 5 {
		println("x=5")
	} else if x > 5 {
		println("x>5")

	} else if x < 5 {
		println("x<5")
	}

	// 带有简短语句的if
	if age := 26; age < 25 {
		println("age< 25")
	} else {
		println("age> 25,", age)
	}
	// println(age) // 02-flow-control.go:84:10: undefined: age
}

func test_newton(x float64) {
	z := float64(1)
	arr := [2]float64{0, 0}
	for i := 0; i < 1000; i++ {
		z -= (z*z - x) / (z * 2)

		arr[i%2] = z

		if arr[0] == arr[1] {
			break
		}

		fmt.Println(z)
	}
	// fmt.Println(arr)
}

// Golang会在每个case语句的最后面添加一行 break 语句
// 除非以 fallthrough 语句结束，否则分支会自动终止
// switch 的 case 无需为常量，且取值不必为整数
func test_switch() {
	fmt.Println("机器平台")
	switch os := runtime.GOOS; os {
	case "darwin":
		println(os)
	case "linux":
		println(os)
	case "windows":
		println(os)
		// fallthrough // 这里的fallthrough 会导致下一个case 执行
	case "plan9":
		println(os)
	default:
		fmt.Printf("%s. \n", os)
	}

	i := 0
	switch i {
	case 0:
		fmt.Printf("i=%v\n", i)
	case f(): // i=0时, f()不会被调用
		println("call f()")
	}

	// case 语句从上到下顺次执行，直到匹配成功时停止
	fmt.Println("When Sat.?")
	today := time.Now().Weekday()
	switch time.Saturday {
	case today + 0:
		println("今天是周六")
	case today + 1:
		println("明天")
	case today + 2:
		println("后天")
	case today + 2:
		println("大后天")
	default:
		println("太遥远了")
	}

	// 没有条件的switch语句 等价于 switch true, 可以简化 冗长的if-else-if
	t := time.Now()
	// switch true {
	switch {
	case t.Hour() < 12:
		println("早上好")
	case t.Hour() < 17:
		println("下午好")
	default:
		println("晚上好")
	}
}

// 延迟调用，参数会立即求值，但直到外层函数返回前该函数都不会被调用
func test_defer(level int) {
	// defer fmt.Println("world")
	// println("hello")

	println("计算中 level", level)
	for i := 0; i < level; i++ {
		// 堆叠 defer, 以栈的形式入栈
		defer println("延迟调用栈", i)
	}
}

func sqrt(x float64) string {
	// if 流程控制
	if x < 0 {
		return sqrt(-x) + "i"
	}
	return fmt.Sprint(math.Sqrt(x))
}

func pow(x, n, max float64) float64 {
	// 带有简短语句的if, v的作用域在if块和else块内
	if v := math.Pow(x, n); v < max {
		return v
	} else {
		fmt.Printf("%g >= %g\n ", v, max)
	} // v 的作用域到这里结束

	return max
}

func f() int {
	println("f() is called")
	return 1
}

func test_sum(c int) int {
	sum := 0
	for i := 0; i < c; i++ {
		sum += i
	}
	println("已完成求和计算")
	return sum
}
