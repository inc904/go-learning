# Lesson 011 - Module

## Topic

Go 的模块 `module`

## Why it matters

模块是 Go 工程的身份根和依赖边界。

没有这个概念，后面你会很难真正理解项目导入路径、依赖管理和多包协作。

## Core idea

这一课先掌握：

- `go.mod` 标识模块根
- 模块名会影响导入路径
- 模块大于包，包属于模块的一部分

## Frontend comparison

- 有点像 `package.json` + 工程根路径的组合角色
- 但 Go 的模块名会直接进入代码导入语句

## Runnable example

- `examples/011-module/go.mod`
- `examples/011-module/main.go`

## What I learned

- 模块是工程级边界
- 包是模块内部的组织单位
- 导入路径和模块名强相关

## Common mistakes

- 混淆包和模块
- 忘记同步修改导入路径

## Questions to revisit

- 一个仓库里什么时候需要多个模块？
- 为什么很多团队不建议随便拆多个模块？

## Practice

1. 修改模块名并同步调整导入
2. 再增加一个子包
3. 自己解释“包”和“模块”的区别

## Project application

- 初始化真实 Go 项目
- 管理依赖
- 组织多包项目

## Review summary

这一课的价值在于建立工程视角，而不只是文件视角。

## Suggested documentation updates

写一句你自己的话来区分 `package` 和 `module`。

## Suggested Git commit

`feat(example): add module basics lesson`
