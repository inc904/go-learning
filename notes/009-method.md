# Lesson 009 - Method

## Topic

Go 的方法与接收者

## Why it matters

方法是让结构体从“数据盒子”走向“带行为的模型”的关键一步。

## Core idea

这一课要掌握：

- 方法其实是绑定到某个类型上的函数
- 值接收者适合读取
- 指针接收者适合修改

## Frontend comparison

- 和 class method 有相似之处
- 但 Go 不靠继承体系来组织方法

## Runnable example

- `examples/009-method/main.go`

## What I learned

- 方法让类型更有表达力
- 接收者类型会影响是否修改原值

## Common mistakes

- 接收者选择不合适
- 方法职责太大

## Questions to revisit

- 什么时候该用普通函数，什么时候该用方法？

## Practice

1. 给 `User` 增加一个 `rename()` 方法
2. 写一个 `Course.publish()` 方法
3. 比较值接收者和指针接收者的表现

## Project application

- 用户对象行为
- 课程状态变更
- 领域模型操作

## Review summary

这一课是“数据模型”向“领域行为”过渡的第一步。

## Suggested documentation updates

写一句你对“方法和普通函数区别”的理解。

## Suggested Git commit

`feat(example): add method basics lesson`
