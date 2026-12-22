package main

import "fmt"

// 定义类型
type Person struct {
	Name string
	Age  int
}

//
// func (p *Person) String() string {
func (p Person) String() string {
	str := fmt.Sprintf("{Name=%v,Age=%v}", p.Name, p.Age)
	return str
	// return fmt.Sprintf("%v (%v years)", p.Name, p.Age)
}

// 内置的 Stringer 接口
type Stringer interface {
	String() string
}

// Stringer接口里面有一个String()方法
func stringer1() {
	p1 := Person{
		Name: "xiaoli",
		Age:  23,
	}
	p2 := Person{
		Name: "里斯",
		Age:  85,
	}

	fmt.Println(p1)
	fmt.Println(p2)
}

type IPaddr [4]byte

func (ipaddr IPaddr) String() string {
	str := fmt.Sprintf("%v.%v.%v.%v", int(ipaddr[0]), int(ipaddr[1]),
		int(ipaddr[2]), int(ipaddr[3]))
	return str
}

func stringer2() {
	hosts := map[string]IPaddr{
		"local": {127, 0, 0, 1},
		"dns":   {8, 8, 8, 8},
	}

	for name, ip := range hosts {
		fmt.Printf("%v: %v\n", name, ip)
	}
}
