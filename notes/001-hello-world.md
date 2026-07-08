# Lesson 001 - Hello World

## Topic

Go 的最小可运行程序

## Why it matters

这是进入 Go 的第一步。

如果不先理解程序入口、标准库输出和运行命令，后面的语法练习就会变成“只会抄代码，不知道代码怎么启动”。

## Core idea

一个最简单的 Go 可执行程序通常包含：

- `package main`
- `func main()`
- 标准库输出，例如 `fmt.Println`

## Frontend comparison

- `main.go` 可以理解为程序入口文件。
- `main()` 类似启动函数。
- `fmt.Println` 的作用接近 `console.log`，但它不是全局函数，而是来自标准库包。

## Runnable example

文件位置：

- `examples/001-hello-world/main.go`

运行命令：

```powershell
go run .\examples\001-hello-world\main.go
```

## What I learned

- Go 可执行程序需要入口
- Go 使用包来组织代码
- 标准库需要显式导入
- 运行 Go 程序最常见的命令是 `go run`

## Common mistakes

- 忘记写 `package main`
- 写了 `main` 包但没有 `main()` 函数
- 使用 `fmt.Println` 却没有导入 `fmt`
- 在错误目录下执行命令

## Questions to revisit

- 为什么 Go 要先写包名？
- 标准库和第三方包的导入方式有什么区别？
- 后面拆文件时，`main.go` 和其他包是什么关系？

## Practice

请自己完成下面练习：

1. 输出你的名字
2. 输出两行文本
3. 故意制造一个导入错误并看懂报错

## Review summary

这一课还没有复杂语法，重点不是记忆，而是建立“Go 程序如何启动”的感觉。

如果你能不看资料自己写出这个例子，说明第一步已经站稳了。

## Suggested documentation updates

完成练习后，可以把你的观察补充到这里，或者追加到 `docs/DAILY.md`。

## Suggested Git commit

初始化 Git 后可使用：

`feat(example): add first hello world example`
