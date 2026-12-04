package main

import "fmt"

func Reverse(s string) string {
	// 按照字节(Byte)翻转
	// b := []byte(s)
	// for i, j := 0, len(b)-1; i < len(b)/2; i, j = i+1, j-1 {
	// 	b[i], b[j] = b[j], b[i]
	// }
	// return string(b)

	// 按照字符(rune, int32)翻转
	r := []rune(s)
	for i, j := 0, len(r)-1; i < len(r)/2; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	input := "This is a test sentence for fuzz testing."
	rev := Reverse(input)
	doubleRev := Reverse(rev)
	fmt.Printf("raw str: %q\n", input)
	fmt.Printf("reversed str: %q\n", rev)
	fmt.Printf("reversed again: %q\n", doubleRev)
}
