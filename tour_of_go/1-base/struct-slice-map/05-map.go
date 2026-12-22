package main

import (
	"fmt"
	"golang.org/x/tour/wc"
	"strings"
)

type Geo struct {
	Lat, Lon float64
}

var sites map[string]Geo

func map1() {
	type Vertex struct {
		Lat, Lon float64
	}

	var m map[string]Vertex
	m = make(map[string]Vertex)
	m["Beijing"] = Vertex{
		Lat: 39.9, Lon: 116.4167,
	}
	m["Shanghai"] = Vertex{
		Lat: 31.14, Lon: 121.29,
	}
	fmt.Printf("%v\n", m)

	/*=====================================*/

	/*
		映射将键映射到值 key value 键值对合集
		映射的零值为 nil 。nil 映射既没有键，也不能添加键。
		make 函数会返回给定类型的映射，并将其初始化备用。
	*/
	sites = make(map[string]Geo, 5)
	sites["zz"] = Geo{12.12, 23.23} //向 nil map中添加会导致： panic: assignment to entry in nil map
	sh := "Shanghai"
	sites[sh] = Geo{123.23, 234.23}
	fmt.Println(sites)
}

// go 字面量
func map2() {
	/* 若顶级类型只是一个类型名，在字面量的各个元素中可以省略该类型 */
	var m = map[string]Geo{
		"Bell":    Geo{40.68433, -74.39967},
		"Google":  Geo{37.42202, -122.08408},
		"Beijing": {12.34, 34.56}, // 这里省略掉了 Geo 自定义类型名称
	}
	fmt.Println(m)
}

func map3() {
	// 插入/更新
	m := map[string]Geo{
		"bj":       {1.1, 2.2},
		"shanghai": {3.3, 4.4},
		"Bell":    Geo{40.68433, -74.39967},
	}

	// 插入
	m["zhengzhou"] = Geo{5.5, 6.6}
	fmt.Printf("%v\n",m["zhengzhou"])
	m["zhengzhou"] = Geo{7.7, 8.8}
	fmt.Printf("%v\n",m["zhengzhou"])

	// 删除
	delete(m, "zhengzhou")
	fmt.Printf("%v\n",m["zhengzhou"])

	// 判断key是否存在
	geo, ok := m["hangzhou"]
	if ok {
		fmt.Printf("%v\n",geo)
	} else {
		println("no m[\"hangzhou\"]")
	}

	m["Google"] = Geo{1.0, 1.0}
	fmt.Println(m)
	fmt.Println(m["Bell"])

	delete(m, "Bell")
	fmt.Println(m)

	elem, ok := m["Bell"] //检测key是否存在，不存在key则会返回零值和false
	fmt.Println(elem, ok)
	// fmt.Println(m["Bell"]) //直接获取某个key的值，不存在key则会返回零值

}

func map4() {
	// map练习
	// wc.Test(Wor)
	// fmt.Printf("Fields are: %q", strings.Fields("  foo bar  baz   "))
	wc.Test(WordCount)
	fmt.Println(WordCount("Ni Ni Ni hao a a a ha ha hi"))
}
func go_map() {
	fmt.Println("========== go map ==========")
	// map1()
	// map2()
	map3()
	// map4()
}

func WordCount(s string) map[string]int {
	var m = make(map[string]int)
	for _, v := range strings.Fields(s) {
		if m[v] != 0 { //直接获取某个key的值，不存在key则会返回零值
			m[v]++
		} else {
			m[v] = 1
		}
	}
	return m
}
