package main

import (
	"example/user/hello/morestrings"
	"fmt"
	"github.com/google/go-cmp/cmp"
)

func main() {
	fmt.Println("hello world 123")

	// 导入本地包
	fmt.Println(morestrings.ReverseRunes("hello world 123321"))

	// 导入第三方包
	fmt.Println(cmp.Diff("Hello world", "Hello Go"))
}
