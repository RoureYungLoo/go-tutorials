package main

import "fmt"

// 泛型函数: 支持[类型参数]的函数
// 类型参数: 位于方括号中, 函数名和参数中间, 类型是一个参数, 支持不同的类型
func Index[T comparable](s []T, x T) int {
	for i, v := range s {
		if v == x {
			return i
		}
	}
	return -1
}

func generics1() {
	slice1 := []int{10, 20, 15, -10}
	fmt.Println(Index(slice1, 15))

	slice2 := []string{"for", "bar", "hello"}
	fmt.Println(Index(slice2, "baz"))
}

// 泛型类型: 支持[类型参数]的类型
type List[T any] struct {
	next *List[T]
	val  T
}

func main() {
	generics1()
}
