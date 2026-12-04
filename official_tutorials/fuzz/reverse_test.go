package main

import (
	"testing"
	"unicode/utf8"
)

// 正常编写的单元测试
// func TestReverse(t *testing.T) {
// 	cases := []struct {
// 		in, want string
// 	}{
// 		{"Hello, world", "dlrow ,olleH"},
// 		{" ", " "},
// 		{"!12345", "54321!"},
// 	}

// 	for _, item := range cases {
// 		rev := Reverse(item.in)
// 		if rev != item.want {
// 			t.Errorf("Reverse: %q, want %q", rev, item.want)
// 		}
// 	}
// }

func FuzzReverse(f *testing.F) {
	cases := []string{"Hello, world", " ", "!12345"}
	for _, item := range cases {
		f.Add(item) // 添加种子语料库
	}

	f.Fuzz(func(t *testing.T, origin string) {
		rev := Reverse(origin)
		doubleRev := Reverse(rev)
		if origin != doubleRev {
			t.Errorf("Before: %q, after: %q", origin, doubleRev)
		}
		if utf8.ValidString(origin) && !utf8.ValidString(rev) {
			t.Errorf("Reverse produced invalid UTF-8 string %q", rev)
		}
	})
}
