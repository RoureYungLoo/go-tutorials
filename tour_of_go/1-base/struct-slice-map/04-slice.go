package main

import (
	"fmt"
	"strings"
	// "golang.org/x/tour/pic"
)

/* 定义切片 */
func slice1() {
	/* go切片：即数组视图，操作切片会操作切片的数组的元素
	类型 []T 表示一个元素类型为 T 的切片

	*/
	primes := [6]int{2, 3, 5, 7, 11, 13}
	var slice []int
	slice = primes[1:4] // 切片，左闭右开区间
	fmt.Println(slice)
}

/* 修改切片 */

/*
1. 修改切片会修改数组
2. 修改数组会影响所有切片

切片并不存储任何数据，它只是描述了底层数组中的一段。
更改切片的元素会修改其底层数组中对应的元素。
与它共享底层数组的切片都会观测到这些修改。
*/
func slice2() {
	// 定义数组
	names := [4]string{
		"zhangsan",
		"wangwu",
		"xiaoming",
		"lisi",
	}

	fmt.Println(names)
	slice_a := names[0:2]
	slice_b := names[1:3]
	fmt.Println(slice_a)
	fmt.Println(slice_b)
	slice_a[1] = "WangWu"
	fmt.Println(slice_a)
	fmt.Println(slice_b)
}

/* 字面量切面 */
func slice3() {
	// 切片字面量
	slice_c := []int{1, 3, 5, 7}
	slice_d := []bool{true, false, false, true}
	slice_e := []Stu{
		{1, false}, {2, true}, {3, true},
		{4, false}, {5, true},
	}

	fmt.Println(slice_c)
	fmt.Println(slice_d)
	fmt.Println(slice_e)

	// 切片默认边界：[0, length]
	// 以下几个切片是等价的. 切片的默认左下标是0，右下标是被切数组（或切片）的长度
	println()
	fmt.Println(slice_e[:])
	fmt.Println(slice_e[0:])
	fmt.Println(slice_e[:5])
	fmt.Println(slice_e[0:5])
	fmt.Println()

	fmt.Println(slice_e[:2])
	fmt.Println(slice_e[1:])
	fmt.Println(slice_e[1:4])
}

/* 切片长度，切片容量 */
func slice4() {
	// 切片长度和容量.
	// 切片长度：所包含的元素个数.
	// 切片容量：从它的第一个元素开始数，到其[底层数组]元素末尾的个数
	var slc = []int{1, 3, 5, 7, 9, 11, 14}
	print_slice(slc)
	slc = slc[:0]
	print_slice(slc)
	slc = slc[:4]
	print_slice(slc)

	var s = slc[1:3]
	print_slice(s) // len = 2, cap = 6

	slc = slc[:7]
	print_slice(slc)
	// slc = slc[:8] // panic: runtime error: slice bounds out of range [:8] with capacity 7
}

/* nil切片 */
func slice5() {
	// nil切片: 零值为nil， 且 长度为0，容量为0，无底层数组
	var slc2 []string //nil 切片的长度和容量为 0 且没有底层数组
	if slc2 == nil {
		fmt.Println(slc2, len(slc2), cap(slc2))
		fmt.Println("slc2:", slc2)
	}
}

/* 切片的切片 */
func slice6() {
	// 切片的切片, 切片的元素可以时任何类型，包括切片类型
	board := [][]string{
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
		[]string{"_", "_", "_"},
	}
	board[0][0] = "X"
	board[2][2] = "O"
	board[1][2] = "X"
	board[1][0] = "O"
	board[0][2] = "X"
	for i := 0; i < len(board); i++ {
		fmt.Printf("%s\n", strings.Join(board[i], " "))
	}

	// 切片的切片
	numbers := []int{23, 12, 42, 32, 51, 16, 27, 14, 49, 29}
	print_slice(numbers)

	s1 := numbers[5:]
	print_slice(s1) // len =5 ,cap = 5

	s2 := s1[:3]
	print_slice(s2) // len = 3, cap =5

	s3 := s2[:2]
	print_slice(s3)
}

/* 切片添加元素 */
func slice7() {
	// 向切片追加元素, 切片会自动扩容，底层数组指向新的
	var slc2 []string
	print_slice2(slc2)
	slc2 = append(slc2, "one")
	slc2 = append(slc2, "2")
	slc2 = append(slc2, "3")
	slc2 = append(slc2, "4")
	slc2 = append(slc2, "5") // len(slc2) = 5, cap = 8, 底层数组扩容了
	print_slice2(slc2)
}

/* 零值切片 */
func slice8() {
	var slc3 = make([]string, 5, 10)
	fmt.Printf("%q\n", slc3)
	print_slice2(slc3)
	var slc4 = make([]string, 5)
	fmt.Printf("%q\n", slc4)
	print_slice2(slc4)

	a := make([]int, 5)
	print_slice(a)

	b := make([]int, 0, 5)
	print_slice(b)

	c := b[:2]
	print_slice(c) // len = 2, cap = 5

	d := c[2:5]
	print_slice(d) // len = 3， cap = 3
}

/* 遍历切片 */
// range slice or range map:每次迭代都会返回两个值。
// 第一个值为当前元素的下标，第二个值为该下标所对应元素的一份副本。
func for_range() {
	var slice = []string{
		"java",
		"go",
		"python",
		"c",
	}

	for index, copyOfIndexValue := range slice {
		// for index := range slc2 {
		// for index, _ := range slc2 { // 跳过值
		// for _, value := range slc2 { // 跳过索引
		fmt.Printf("%d %q\n", index, copyOfIndexValue)
	}

	var scores = []int{11, 22}

	var stu = []Stu2{
		{id: 1, gender: false},
		{id: 2, gender: false},
		{id: 3, gender: false, scores: scores},
		{id: 4, gender: false},
		{id: 5, gender: false},
	}

	for i, v := range stu {
		fmt.Printf("%d %v\n", i, v)
	}

	for _, v := range stu {
		// v.scores = []int{12, 34} // 修改了scores的指向，不会影响原切片的元素
		if v.scores != nil {
			v.scores[0] = 99
		}
		// stu[i].scores = []int{12, 34}
	}

	for i, v := range stu {
		fmt.Printf("%d %v\n", i, v)
	}
}

type Stu struct {
	id     int
	gender bool
}

type Stu2 struct {
	id     int
	gender bool
	scores []int
}

func print_slice(s []int) {
	fmt.Printf("lend = %d, cap = %d , %v\n", len(s), cap(s), s)
}
func print_slice2(s []string) {
	fmt.Printf("lend = %d, cap = %d , %q\n", len(s), cap(s), s)
}

func Pic(dx /*每个切片元素个数*/, dy /*切片长度*/ int) [][]uint8 {
	var ret = make([][]uint8, dy)
	for x := range ret {
		inner := make([]uint8, dx)
		for y := range inner {
			// inner[y] = uint8(x * y)
			// inner[y] = uint8(x ^ y)
			inner[y] = uint8(x/2 + y/2)
			// inner[y] = uint8(x%(y+1))
		}
		ret[x] = inner
	}
	return ret
}

func go_slice() {
	fmt.Println("========== go slice ==========")
	// slice1()
	// slice2()
	// slice3()
	// slice4()
	// slice5()
	// slice6()
	// slice7()
	// slice8()
	for_range()

	// 练习
	// pic.Show(Pic)

}
