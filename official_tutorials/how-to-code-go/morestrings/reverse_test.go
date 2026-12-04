package morestrings

import "testing"

// go 单元测试
func TestReverseRunes(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Hello, world", "dlrow ,olleH"},
		{"Hello, 世界", "界世 ,olleH"},
		{"", ""},
	}

	for _, item := range cases {
		got := ReverseRunes(item.in)
		if got != item.want {
			t.Errorf("TestReverseRunes(%q) == %q, want %q", item.in, got, item.want)
		}
	}
}
