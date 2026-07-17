# Lesson 012 - Error

## Topic

Go 的显式错误处理

## Why it matters

这是 Go 最核心、最高频的工程习惯之一。

你后面读真实项目代码时，会反复看到 `value, err := ...`，这一课就是在给那个模式打基础。

## Core idea

这一课先掌握：

- 函数可以返回错误
- 错误和正常结果并列返回
- 调用方要显式判断 `err`

## Frontend comparison

- 不像 JavaScript 主要靠异常机制
- 更像“函数把失败信息显式带回来”

## Runnable example

- `examples/012-error/main.go`

## What I learned

- `error` 是 Go 非常基础的返回值模式
- `err != nil` 是高频判断
- 错误处理通常靠近出错点

## Common mistakes

- 忘记处理错误
- 错误文案含糊
- 过度嵌套导致代码变难读

## Questions to revisit

- 什么是包装错误？
- 什么情况下应该自定义错误类型？

## Practice

1. 写一个输入校验函数返回错误
2. 写一个查找函数，不存在时返回错误
3. 比较错误返回和前端异常捕获的差别

## Project application

- 请求参数校验
- 数据库查询失败处理
- 文件或网络调用失败处理

## Review summary

这一课的关键是建立“错误是正常流程的一部分”这个 Go 心智模型。

## Suggested documentation updates

写一句你对 Go 显式错误风格的第一印象。

## Suggested Git commit

`feat(example): add error handling basics lesson`
