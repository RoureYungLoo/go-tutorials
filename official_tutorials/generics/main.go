package main

import "fmt"

// 整数相加
func SumInts(m map[string]int64) int64 {
	var s int64
	for _, v := range m {
		s += v
	}
	return s
}

// 浮点数相加
func SumFloats(m map[string]float64) float64 {
	var s float64
	for _, v := range m {
		s += v
	}
	return s
}

// 泛型函数: 类型参数化
func SumGenerics[KEY comparable, VALUE int64 | float64](m map[KEY]VALUE) VALUE {
	var s VALUE

	for _, v := range m {
		s += v
	}
	return s
}

// 声明类型约束
type Number interface {
	int64 | float64
}

func SumNumbers[K comparable, V Number](m map[K]V) V {
	var s V
	for _, v := range m {
		s += v
	}
	return s
}

func main() {
	ints := map[string]int64{
		"17pro":     7999,
		"mate70air": 3999,
	}

	floats := map[string]float64{
		"phone":  2340.5,
		"tablet": 1550.55,
	}

	fmt.Printf("整数相加: %v\n", SumInts(ints))
	fmt.Printf("小数相加: %v\n", SumFloats(floats))
	fmt.Printf("泛型相加整数: %v\n", SumGenerics[string, int64](ints))     // 调用泛型函数时, 带上类型参数
	fmt.Printf("泛型相加小数: %v\n", SumGenerics[string, float64](floats)) // 调用泛型函数时, 带上类型参数
	fmt.Printf("泛型相加整数: %v\n", SumGenerics(ints))                    // 调用泛型函数时, 省略类型参数
	fmt.Printf("泛型相加小数: %v\n", SumGenerics(floats))                  // 调用泛型函数时, 省略类型参数
	fmt.Printf("泛型相加小数: %v\n", SumNumbers(ints))                     // 接口类型
	fmt.Printf("泛型相加小数: %v\n", SumNumbers(ints))                     // 接口类型

}
