# Lesson 005 - Slice

## Topic

Go 的切片 `slice`

## Why it matters

切片几乎是 Go 日常开发里最常见的数据结构之一。

你后面只要开始接 API、查数据库、做批量处理，就会频繁遇到它。

## Core idea

这一课先掌握 5 个基本动作：

- 创建切片
- 追加元素
- 获取长度
- 遍历切片
- 截取子切片

## Frontend comparison

- 它最像 JavaScript 的数组。
- 但 Go 的切片更强调类型统一和明确边界。
- 很多前端里用数组做的事，在 Go 里都会先想到 `slice`。

## Runnable example

- `examples/005-slice/main.go`

## What I learned

- 切片是 Go 常用列表结构
- `append` 是常见扩容方式
- `range` 是遍历常用写法

## Common mistakes

- 忘记保存 `append` 结果
- 截取越界
- 对长度和容量概念还没区分

## Questions to revisit

- 切片和数组到底有什么根本区别？
- 容量 `cap` 为什么重要？

## Practice

1. 写一个整数切片并求和
2. 打印第一个和最后一个元素
3. 写一个只取中间部分的新切片

## Project application

- 查询结果列表
- 批量导入数据
- 返回分页结果

## Review summary

这一课的目标不是掌握底层原理，而是先把切片当成高频列表工具用顺。

## Suggested documentation updates

做完练习后，把你对切片和 JS 数组差异的第一印象写到这里。

## Suggested Git commit

`feat(example): add slice basics lesson`
