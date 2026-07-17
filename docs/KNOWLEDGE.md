# Knowledge Base

## Go 基础阶段复盘（004-013）

### What I learned

这一阶段已经完成了从“会写单个语句”到“能理解 Go 基础工程结构”的第一轮过渡。

核心内容包括：

- `if`、`for`、`switch` 的控制流
- `slice` 和 `map` 两种高频数据结构
- `struct`、`pointer`、`method` 的组合使用
- `package`、`module` 的代码组织方式
- `error` 的显式处理
- `interface` 的最小行为抽象理解

### Why it matters

这一段不是在背语法，而是在搭后续所有 Go 学习的地基。

如果这一阶段学扎实，后面进入 Gin、数据库、并发和项目分层时，理解成本会明显降低。

### Key concepts

#### 1. 控制流

- Go 的条件判断必须是明确布尔值
- Go 没有 `while`，统一使用 `for`
- `switch` 适合多分支判断，默认不需要 `break`

#### 2. 数据结构

- `slice` 是最常用的列表结构
- `map` 适合键值查找
- `struct` 负责表达业务实体

#### 3. 值与引用语义

- 默认传递的是值副本
- 指针让我们能够显式修改原始数据
- 方法中的值接收者和指针接收者会影响行为

#### 4. 代码组织

- `package` 是职责边界
- `module` 是工程根和导入路径边界
- `main` 包负责程序入口

#### 5. Go 风格

- 错误通过返回值显式传递
- 接口优先描述行为，而不是结构
- 不要为了抽象而提前引入复杂设计

### Code example

这一阶段最有代表性的代码片段是：

- `examples/008-pointer/main.go`
- `examples/009-method/main.go`
- `examples/012-error/main.go`
- `examples/013-interface-intro/main.go`

这 4 个例子分别代表：

- 如何修改原值
- 如何把行为绑定到类型上
- 如何显式处理失败
- 如何用最小抽象统一行为

### Common mistakes

- 把 `slice` 和数组混为一谈
- 把 `map` 当成有序结构
- 不清楚什么时候应该用指针
- 过早引入接口
- 看到 `error` 就想模仿 `try/catch`
- 还没理解包边界就开始过度拆目录

### Relation to previous knowledge

如果用前端经验来连接，这一阶段可以这样理解：

- `slice` 类似更严格的 JS 数组
- `map` 介于 JS 对象和 `Map` 之间
- `struct` 类似更稳定的 TypeScript 数据模型
- `method` 有点像 class method，但不依赖 class 体系
- `interface` 更像“行为契约”，不是 TS 那种结构声明
- `error` 是显式返回风格，不是异常捕获风格

### Questions to revisit

- `slice` 和数组的根本区别到底是什么？
- 什么场景下必须使用指针，什么场景下没必要？
- `method` 和普通函数边界应该怎么判断？
- `package` 和 `module` 在真实项目里怎么配合？
- `interface` 为什么常在消费方定义？

### Stage summary

完成 `004` 到 `013` 后，你应该已经能做到：

- 看懂基础 Go 示例
- 自己写简单数据模型
- 用函数和方法拆逻辑
- 理解包和模块的最基本组织方式
- 读懂常见 `value, err := ...` 风格代码

下一步最适合做的不是继续堆新知识，而是做一次综合练习，把这些点真正串起来。

### Git commit

`docs(go): add stage review for lessons 004 to 013`
