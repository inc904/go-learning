# Lesson 007 - Struct

## Topic

Go 的结构体 `struct`

## Why it matters

结构体是 Go 里最基础的建模方式。

只要进入真实项目，你几乎一定会写用户结构体、请求结构体、响应结构体、配置结构体。

## Core idea

这一课先掌握：

- 如何定义结构体
- 如何创建实例
- 如何读取和修改字段

## Frontend comparison

- 可以把它类比成更严格、更稳定的 TypeScript 数据对象。
- 它不是 class 的完全替代品，更偏向“数据结构”本身。

## Runnable example

- `examples/007-struct/main.go`

## What I learned

- 结构体适合表达实体
- 多个相关字段可以被组织成一个清晰对象
- 字段命名会直接影响代码可读性

## Common mistakes

- 结构体职责不清
- 字段太多、边界混乱
- 命名不表达业务含义

## Questions to revisit

- 什么时候该拆成多个结构体？
- 结构体和方法会怎么配合？

## Practice

1. 定义一个 `Course` 结构体
2. 定义一个 `User` 结构体
3. 打印并修改其中一个字段

## Project application

- 用户模型
- API 请求体
- 数据库记录映射

## Review summary

这一课是从“值”迈向“模型”的关键一步。

## Suggested documentation updates

补一句你对 `struct` 和 TS 对象差别的第一印象。

## Suggested Git commit

`feat(example): add struct basics lesson`
