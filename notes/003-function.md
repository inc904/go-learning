# Lesson 003 - Function

## Topic

Go 的函数、参数、返回值和多返回值

## Why it matters

函数是把大问题拆成小步骤的基础工具。

你后面写后端代码时，不会把“读请求、校验参数、执行业务、拼响应”全写在一个地方，而是会拆成多个函数。现在学函数，就是在提前建立这种工程习惯。

## Core idea

这一课需要掌握的核心只有 4 个：

- 如何定义函数
- 如何传入参数
- 如何返回一个结果
- 如何返回多个结果

## Frontend comparison

- Go 函数和 JavaScript 函数一样，都是可复用逻辑单元。
- 不同点是 Go 的参数和返回值类型更明确。
- Go 的多返回值很常见，尤其在错误处理里，后面你会经常看到 `value, err := ...`。

## Runnable example

文件位置：

- `examples/003-function/main.go`

运行命令：

```powershell
go run .\examples\003-function\main.go
```

## What I learned

- Go 函数可以接收参数并返回结果
- 返回值类型必须显式声明
- 多返回值是 Go 的常见风格
- 函数能帮助代码避免堆在 `main()` 里

## Common mistakes

- 忘记写返回值类型
- 返回的值和声明类型不一致
- 过早把太多逻辑塞进一个函数
- 没有给函数起清晰的名字

## Questions to revisit

- 什么时候函数应该只做一件事？
- 多返回值除了示例里的写法，实际项目里最常见的场景是什么？
- 为什么 Go 常用返回值而不是异常机制来传递结果和错误？

## Practice

请自己完成下面练习：

1. 写一个 `multiply(a, b int) int`
2. 写一个 `introduce(name string, role string) string`
3. 写一个返回两个整数的函数，然后分别打印它们

## Project application

以后在项目里，函数会出现在这些位置：

- 处理请求参数
- 执行业务逻辑
- 查询数据库
- 组装响应数据

## Review summary

这一课真正重要的不是“函数语法”，而是开始形成一个习惯：

看到一段重复逻辑时，先想它能不能被提炼成一个函数。

## Suggested documentation updates

做完练习后，把你对“多返回值为什么有用”的理解补充到这里。

## Suggested Git commit

`feat(example): add function basics example`
