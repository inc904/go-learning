# Lesson 010 - Package

## Topic

Go 的包组织基础

## Why it matters

包决定了代码如何被拆分、如何被复用，也决定了项目是否容易维护。

## Core idea

这一课先掌握：

- 包是代码组织边界
- `main` 是入口包
- 其他包负责承载具体职责

## Frontend comparison

- 类似前端模块拆分
- 但 Go 更强调“按职责聚合”，而不是仅仅按文件切开

## Runnable example

- `examples/010-package/main.go`
- `examples/010-package/profile/user.go`

## What I learned

- Go 项目会通过包拆分职责
- 一个包里通常放同一类能力
- 包边界会影响可读性和可维护性

## Common mistakes

- 过早拆太多包
- 一个包承担多个无关角色

## Questions to revisit

- 什么时候该拆出新包？
- 包和模块是什么关系？

## Practice

1. 新增一个 `course` 包
2. 给 `profile` 包增加更多函数
3. 思考哪些逻辑应该留在 `main`

## Project application

- 按领域拆分用户、课程、认证等包
- 保持主程序入口简洁

## Review summary

这一课是从“单文件示例”向“可维护工程结构”过渡的开始。

## Suggested documentation updates

写一句你对“包为什么不是越多越好”的理解。

## Suggested Git commit

`feat(example): add package basics lesson`
