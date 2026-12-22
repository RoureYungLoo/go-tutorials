package main

import (
	"fmt"
	"sync"
	"time"
)

type SafeCounter struct {
	v   map[string]int
	mux sync.Mutex
}

func (c *SafeCounter) Inc(key string) {
	// 加锁
	c.mux.Lock()
	c.v[key]++
	// 解锁
	c.mux.Unlock()
	//去掉lock unlock会报错： fatal error: concurrent map writes
}

func (c *SafeCounter) Value(key string) int {
	c.mux.Lock()
	defer c.mux.Unlock()
	return c.v[key]
}

func sum(a, b, c int) int {
	fmt.Println(a + b + c)
	return a + b + c
}

func say(s string) {
	for i := 0; i < 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Println(s)
	}
}

func goroutine1() {
	// 开启下一个新的golang协程
	go say("world")
	// 当前协程
	say("hello")

	go sum(1, 2, 3)
	// time.Sleep(100 * time.Microsecond)
	sum(4, 5, 6)
}

// 通道创建与读写
func goroutine2() {
	s := []int{7, 2, 8, -9, 4, 0}

	// 创建 channel
	c := make(chan int)

	go sum_channel(s[:len(s)/2], c)
	go sum_channel(s[len(s)/2:], c)

	// 从通道接收
	x, y := <-c, <-c
	fmt.Println(x, y, x+y) // x, y 的顺序不确定
}

// 带缓冲的通道
func goroutine3() {
	// 通道缓冲；通道可以是带缓冲的，仅当通道的缓冲区填满后，向其发送数据时才会阻塞。当缓冲区为空时，接受方会阻塞。
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	// ch <- 3 //fatal error: all goroutines are asleep - deadlock!
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	// fmt.Println(<-ch) // fatal error: all goroutines are asleep - deadlock!
}

// range , close
func goroutine4() {
	c := make(chan int, 10)
	go fibonacci(cap(c), c)
	for i := range c { // for range 可以从通道接受值，直至通道关闭
		fmt.Println(i)
	}
}

func goroutine5() {
	// select 语句：使一个 Go 程可以等待多个通信操作
	// 阻塞到某个分支可以继续执行为止，这时就会执行该分支。当多个分支都准备好时会随机选择一个执行
	chn := make(chan int)
	quit := make(chan int)
	go func() {
		for i := 0; i < 15; i++ {
			time.Sleep(200 * time.Millisecond)
			fmt.Println("--- ", <-chn) // 从chn里拿
		}
		quit <- 0 // 向通道发送
	}()
	fibonacci2(chn, quit)
}

func goroutine6() {
	// select default分支：当 select 中的其它分支都没有准备好时，default 分支就会执行。
	start := time.Now()
	tick := time.Tick(100 * time.Millisecond)
	boom := time.After(500 * time.Millisecond)
	elapsed := func() time.Duration {
		return time.Since(start).Round(time.Millisecond)
	}
	for {
		select {
		case <-tick:
			fmt.Printf("[%6s] tick.\n", elapsed())
		case <-boom:
			fmt.Printf("[%6s] BOOM!\n", elapsed())
			return
		// default 分支可以在不阻塞的情况下尝试发送或接收
		default:
			fmt.Printf("[%6s]     .\n", elapsed())
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func goroutine7() {
	// 互斥锁
	counter := SafeCounter{v: make(map[string]int)}
	for i := 0; i < 1000; i++ {
		go counter.Inc("somekey")
	}
	time.Sleep(time.Second)
	fmt.Println(counter.Value("somekey"))
}

func go_goroutine() {
	fmt.Println("========== go goroutine ==========")
	// golang goroutine 是由 Go 运行时管理的轻量级线程
	// 启动一个新的golang 协程并运行
	// Go 协程在相同的地址空间中运行，因此在访问共享的内存时必须进行同步

	// goroutine1()
	// goroutine2()
	// goroutine3()
	// goroutine4()
	// goroutine5()
	goroutine7()

}

// 通道是带有类型的管道; 通道在使用前必须创建; 默认无缓冲且会阻塞
func sum_channel(s []int, c chan int) {
	sum := 0
	for _, v := range s {
		sum += v
	}
	// 向通道发送
	c <- sum
}

func fibonacci(n int, c chan int) {
	x, y := 0, 1
	for i := 0; i < n; i++ {
		// 向通道发送
		c <- x
		x, y = y, x+y
	}
	close(c) // 关闭通道
}

func fibonacci2(chn, quit chan int) {
	x, y := 0, 1
	for {
		// 等待 通道就绪
		select {
		case chn <- x: // 发送给chn
			x, y = y, x+y
		case <-quit: // 从 quit 取值
			fmt.Println("quit:")
			return
		}
	}
}
