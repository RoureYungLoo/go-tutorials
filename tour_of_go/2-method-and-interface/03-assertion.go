package main

import (
	"fmt"
)

// 类型断言:  访问接口的底层类型的值
func assert1() {
	var itr interface{} = "hello"
	s := itr.(string)
	fmt.Println(s)

	s, ok := itr.(string)
	fmt.Println(s, ok)

	// 测试接口底层值的类型
	f, ok := itr.(float64) // 底层值, true/false
	fmt.Println(f, ok)     // 底层类型零值, true/false

	// f = itr.(float64) // panic: interface conversion: interface {} is string, not float64

}

// 类型选择:  判断类型

func assert2(itr interface{}) {
	// var typ=itr.(type) // 不能单独用, 必须和switch一跨用

	// switch typ {
	switch typ := itr.(type) {
	case int:
		fmt.Printf("%v type: int\n", typ)
	case string:
		fmt.Printf("%v type: string\n", typ)
	default:
		fmt.Printf("unknown type: %T\n", typ)
		// 注意未匹配时, typ和itr的接口类型相等,接口值也相等
		fmt.Printf("%v %T\n", itr, itr)
		fmt.Printf("%v %T", typ, typ)
	}

}

func go_assert() {
	// assert1()
	assert2("123")
	assert2(456)
	assert2([]int{1, 2, 3})
}
