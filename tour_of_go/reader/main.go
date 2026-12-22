package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/tour/reader"
)

/*
io.Reader 数据读取, 可以读取文件, 网络连接, 压缩器, 加密器
func (r *Reader) Read(b []byte) (n int, err error) {
[]byte : byte切片
*/
func reader1() {
	rdr := strings.NewReader("Hello Wrold 1234 5678 9")
	buf := make([]byte, 4)
	for {
		n, err := rdr.Read(buf)
		fmt.Printf("n = %v, err = %v, buf = %v\n", n, err, buf)
		fmt.Printf("buf[:n] = %q\n", buf[:n])
		if err == io.EOF {
			break
		}
	}
}

type MyReader struct{}

func (mr MyReader) Read(b []byte) (n int, err error) {
	for i := range b {
		b[i] = 'A'
	}
	return len(b), nil
}

func reader2() {
	var mr MyReader = MyReader{}
	reader.Validate(mr)
}

type rot13Reader struct {
	r io.Reader
}

func rot13(b byte) byte {
	switch {
	case 'a' <= b && b <= 'z':
		return 'a' + (b-'a'+13)%26
	case 'A' <= b && b <= 'Z':
		return 'A' + (b-'A'+13)%26
	}
	return b
}

func (r13reader rot13Reader) Read(buf []byte) (nread int, err error) {
	n, err := r13reader.r.Read(buf)
	// 对已经读到buf里面的数据进行处理
	for i := 0; i < n; i++ {
		buf[i] = rot13(buf[i])
	}
	return n, err
}

func reader3() {
	rdr := strings.NewReader("Lbh penpxrq gur pbqr!")
	r := rot13Reader{rdr}
	io.Copy(os.Stdout, &r)

}

func main() {
	// reader1()
	// reader2()
	reader3()
}
