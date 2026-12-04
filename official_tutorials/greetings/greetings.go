package greetings

// import "fmt"

import (
	"errors"
	"fmt"
	"math/rand"
)

// 自定义模块示例
func Hello(name string) (string, error) {
	if name == "" {
		return "", errors.New("name can't be empty")
	}
	// message := fmt.Sprintf("hi, %v. welcome", name)
	message := fmt.Sprintf(randomFormat(), name)
	// message := fmt.Sprint(randomFormat())
	return message, nil
}

// 随机招呼语
func randomFormat() string {
	formats := []string{
		"你好，%v!",
		"Hello, %v!",
		"Glad to see you, %v",
	}

	return formats[rand.Intn(len(formats))]
}

// 跟不同的人打招呼
func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string)
	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}
