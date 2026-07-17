# Student Manager CLI

## 项目定位

这是基础阶段后的第一个综合练习，不是长期主项目。

它的目标不是做复杂功能，而是把 `004` 到 `013` 里学过的基础能力串起来，形成一次真正的“从知识点到小程序”的过渡。

## 为什么这个练习合适

学生管理 CLI 能自然覆盖这些能力：

- `struct`：定义学生模型
- `slice`：保存学生列表
- `map`：可选，用于按 ID 快速查找
- `function`：拆分添加、查询、打印逻辑
- `method`：给学生模型增加展示行为
- `pointer`：修改学生状态
- `error`：处理非法输入或查找失败
- `package`：拆分模型与命令逻辑

## 第一版目标

建议只做 4 个核心功能：

1. 添加学生
2. 查看全部学生
3. 按 ID 查找学生
4. 更新学生状态

## 推荐数据模型

```go
type Student struct {
    ID     int
    Name   string
    Age    int
    Active bool
}
```

## 推荐目录结构

```text
projects/student-manager-cli/
├── go.mod
├── main.go
├── student/
│   └── student.go
└── service/
    └── student_service.go
```

## 推荐学习步骤

1. 先只写内存版，不接数据库
2. 先把 `struct + slice + function` 跑通
3. 再引入 `method`
4. 再补 `error`
5. 最后再考虑拆包

## 最小功能验收

完成第一版后，你应该能做到：

- 能新增一条学生数据
- 能打印全部学生
- 能根据 ID 查找学生
- 能修改学生的 `Active` 状态
- 能对找不到学生时返回错误

## 常见过度设计

- 一上来就加数据库
- 一开始就写很多接口
- 先拆很复杂的目录结构
- 把输入解析、业务逻辑、输出全混在 `main.go`

## 下一步

最适合的推进顺序是：

1. 先创建项目骨架
2. 先实现内存版学生列表
3. 再逐步补错误处理和拆包

## 建议的 Git 提交

`feat(project): scaffold student manager cli exercise`
