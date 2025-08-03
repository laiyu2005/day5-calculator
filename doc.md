| 概念       | 关键字/示例                                    | 白话解释     |
| -------- | ----------------------------------------- | -------- |
| 函数       | `func Add(a, b float64) float64`          | 可复用代码块   |
| 多返回值     | `func Div(a, b float64) (float64, error)` | 同时给结果+错误 |
| error 类型 | `errors.New("divide by zero")`            | Go 的错误约定 |
| defer    | `defer f.Close()`                         | 函数退出前执行  |
| 日志文件     | `os.OpenFile + log.New`                   | 记录运行信息   |
