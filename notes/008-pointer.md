# Lesson 008 - Pointer

## Topic

Go 的指针基础

## Why it matters

指针不是为了炫技，而是为了清楚地控制“我是在改副本，还是在改原值”。

## Core idea

这一课先掌握：

- 如何拿到变量地址
- 如何把地址传给函数
- 为什么这样能修改原值

## Frontend comparison

- 它能帮助你更准确地理解前端里对象的引用行为。
- Go 把这件事显式化了，所以更适合建立扎实心智模型。

## Runnable example

- `examples/008-pointer/main.go`

## What I learned

- `&` 用来取地址
- `*Type` 表示指针类型
- 用指针可以修改原始结构体

## Common mistakes

- 把指针理解成“很危险的高级语法”
- 不知道什么时候该用值，什么时候该用指针

## Questions to revisit

- 结构体方法为什么经常用指针接收者？
- 哪些场景下没必要上指针？

## Practice

1. 写一个 `updateName` 函数修改结构体字段
2. 写一个不使用指针的对照版本
3. 比较两者输出差异

## Project application

- 更新用户信息
- 修改配置结构体
- 在函数中直接变更对象状态

## Review summary

这一课的关键不是记符号，而是分清“副本”和“原值”。

## Suggested documentation updates

写一句你对“为什么 Go 要显式用指针”的理解。

## Suggested Git commit

`feat(example): add pointer basics lesson`
