package main

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// 定义自定义类型
type MyError struct {
	When time.Time
	What string
}

/* 内置 error 接口
type error interface {
	Error() string
	}
*/

// 实现接口 error
func (err *MyError) Error() string {
	return fmt.Sprintf(
		"at %v, %s",
		err.When, err.What,
	)
}

func run() error {
	return &MyError{
		time.Now(), "it didn't work",
	}
}

type ErrNeg float64

func (e ErrNeg) Error() string {
	return fmt.Sprintf("cannot Sqrt negative number: %v\n", float64(e))
}

func sqrt(x float64) (string, error) {
	// if 流程控制
	if x < 0 {
		return "", ErrNeg(x)
	}
	return fmt.Sprint(math.Sqrt(x)), nil
}

func go_error() {
	err := run()
	if err != nil {
		fmt.Println(err)
	}

	i, err := strconv.Atoi("42")
	if err != nil {
		fmt.Printf("convert error: $%v\n", err)
		return
	}
	fmt.Printf("convert success: i = %v\n", i)

	var res string
	res, err = sqrt(-5)
	if err!=nil {
		fmt.Println(err)
	}

	fmt.Printf(res)

}
