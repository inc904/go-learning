# Lesson 002 - Variable

## Topic

Go 的变量、常量和类型推断

## Why it matters

变量是组织数据的最小单位。

前端里我们经常先写 UI 和逻辑，再慢慢感受到变量的重要性；但在 Go 这种后端语言里，变量和类型意识会更早、更频繁地出现。

## Core idea

这一课需要掌握的只有 4 个点：

- `var name type = value`
- `name := value`
- `const name = value`
- Go 会根据初始值推断类型

## Frontend comparison

- Go 不像 JavaScript 那样主要依赖动态类型。
- TypeScript 是“开发期类型系统”，Go 的类型检查是编译期强约束。
- `:=` 很适合和 TypeScript 里的“根据赋值推断类型”做类比，但 Go 的语法更直接。

## Runnable example

文件位置：

- `examples/002-variable/main.go`

运行命令：

```powershell
go run .\examples\002-variable\main.go
```

## What I learned

- Go 变量常用 `var` 或 `:=`
- `:=` 同时完成声明和赋值
- 常量不能被重新赋值
- Go 会主动检查未使用变量

## Common mistakes

- 在函数外使用 `:=`
- 声明变量后不使用
- 混淆常量和变量
- 以为 Go 会自动帮你做很多隐式类型转换

## Questions to revisit

- 什么情况下更适合用 `var` 而不是 `:=`？
- Go 为什么对未使用变量这么严格？
- 常量能否用于所有类型？

## Practice

请自己完成下面练习：

1. 新增 3 个不同类型的变量并输出
2. 用 `:=` 写一个布尔变量和一个浮点数变量
3. 故意声明一个变量但不使用，看看报错长什么样

## Project application

以后写 API 时，这一课会体现在很多地方：

- 接收配置值
- 保存请求参数
- 组织数据库查询结果
- 维护函数中的中间状态

## Review summary

这一课的重点不是“会写很多变量”，而是建立 Go 的类型感。

只要你开始习惯“声明时就想清楚数据是什么”，后面学函数、结构体和接口都会更顺。

## Suggested documentation updates

做完练习后，把你对 `var` 和 `:=` 的区别写成一句自己的话补充到这里。

## Suggested Git commit

`feat(example): add variable basics example`
