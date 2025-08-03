package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// 计算函数：返回结果或错误
func calculate(a, b float64, op string) (float64, error) {
	switch op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, errors.New("除数不能为 0")
		}
		return a / b, nil
	default:
		return 0, errors.New("未知运算符")

	}
}
func main() {
	fmt.Println("=== 命令行计算器 ===")
	fmt.Println("输入格式: 数字 运算符 数字 (例 3 + 4)")
	fmt.Println("输入 q 退出")

	//创建日志文件
	logFile, err := os.OpenFile("calc.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal("无法打开日志文件:", err)
	}
	defer logFile.Close()
	logger := log.New(logFile, "CLAC: ", log.LstdFlags)
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print(">>> ")
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "q" || line == "quit" {
			fmt.Println("再见! ")
			return
		}
		parts := strings.Fields(line)
		if len(parts) != 3 {
			fmt.Println("格式错误,请输入: 数字 运算符 数字")
			continue
		}
		a, err1 := strconv.ParseFloat(parts[0], 64)
		op := parts[1]
		b, err2 := strconv.ParseFloat(parts[2], 64)
		if err1 != nil || err2 != nil {
			fmt.Println("数字解析失败, 请检查输入")
			continue
		}
		res, err := calculate(a, b, op)
		if err != nil {
			fmt.Println("错误:", err)
			logger.Printf("Error: %v %s %v -> %v", a, op, b, err)
			continue
		}
		fmt.Printf("结果: %.4f\n", res)
		logger.Printf("%v %s %v = %.4f", a, op, b, res)
	}
}
