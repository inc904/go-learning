# Lesson 013 - Interface Intro

## Topic

Go 接口的最小入门理解

## Why it matters

接口是 Go 抽象能力的重要来源，但它的正确使用前提是先理解“为什么需要抽象”。

## Core idea

这一课只掌握 3 件事：

- 接口描述行为，不主要描述数据形状
- 类型只要方法匹配，就实现接口
- 接口应该来自真实需要，而不是预设

## Frontend comparison

- 和 TypeScript interface 名字相同，但侧重点不同
- TS 更偏结构约束，Go 更偏行为约束

## Runnable example

- `examples/013-interface-intro/main.go`

## What I learned

- 一个接口可以统一多个不同类型的行为
- Go 不需要显式声明实现关系
- 接口用早了很容易过度设计

## Common mistakes

- 刚写类型就急着抽接口
- 不清楚真实变化点却先抽象

## Questions to revisit

- 什么情况下应该暂时不用接口？
- 为什么很多 Go 代码会在“消费方”定义接口？

## Practice

1. 写一个 `Runner` 接口
2. 让两个不同类型都实现它
3. 写一个统一调用接口的方法

## Project application

- 可替换服务实现
- 解耦依赖
- 便于测试替身

## Review summary

这一课最重要的收获不是“学会接口语法”，而是知道现在不要滥用接口。

## Suggested documentation updates

用你自己的话写一句：Go interface 和 TS interface 最大差别是什么。

## Suggested Git commit

`feat(example): add interface intro lesson`
