package main // 声明包

// import "fmt" // 导入包
// import "rsc.io/quote"

// 导入自定义模块
import (
	"example.com/greetings"
	"fmt"
	"log"
	"rsc.io/quote"
)

func main() { // main函数

	log.SetPrefix("greetings: ")
	log.SetFlags(0)

	fmt.Println("hello world")
	fmt.Println(quote.Go())

	// message := greetings.Hello("Tom")
	// fmt.Println(message)

	message, err := greetings.Hello("Lee")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(message)

	names := []string{
		"XiaoMing",
		"Sam",
		"Tim",
	}

	messages, err := greetings.Hellos(names)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(messages)

}
