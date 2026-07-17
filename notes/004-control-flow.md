# Lesson 004 - Control Flow

## Topic

Go 的 `if`、`for`、`switch`

## Why it matters

控制流是把静态代码变成动态逻辑的关键。

无论是判断用户是否登录、遍历数据、根据状态返回不同结果，本质上都离不开这几个结构。

## Core idea

这一课的重点是：

- 用 `if` 处理条件判断
- 用 `for` 处理循环
- 用 `switch` 处理多分支选择

## Frontend comparison

- Go 的 `if` 比 JavaScript 更严格，不支持模糊的 truthy / falsy 习惯。
- Go 的 `for` 同时承担了 `for` 和 `while` 的角色。
- `switch` 在后端分支处理中很常见，尤其适合状态判断。

## Runnable example

文件位置：

- `examples/004-control-flow/main.go`

运行命令：

```powershell
go run .\examples\004-control-flow\main.go
```

## What I learned

- Go 的条件判断要求明确布尔表达式
- Go 没有 `while`
- `switch` 写法简洁，默认不穿透

## Common mistakes

- 想当然地使用 JS 风格的真值判断
- 分支过长却不考虑 `switch`
- 循环条件写错导致少一次或多一次

## Questions to revisit

- 什么情况下优先用 `switch`？
- Go 的 `for` 还有哪些常见写法？

## Practice

1. 写一个判断年龄阶段的函数
2. 写一个从 10 累加到 1 的循环
3. 写一个 `switch` 判断月份所属季度

## Project application

- 校验请求参数
- 判断用户角色
- 遍历结果列表

## Review summary

这一课的价值在于建立流程控制意识，而不是记住语法符号本身。

## Suggested documentation updates

做完练习后，把你对“Go 为什么只保留 `for`”的理解补到这里。

## Suggested Git commit

`feat(example): add control flow basics lesson`
