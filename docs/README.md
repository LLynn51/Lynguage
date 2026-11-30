# Lynguage 官方文档

本目录记录当前 Lynguage 实现提供的语言能力和使用方法。

## 文档入口

| 文档 | 内容 | 适用对象 |
| --- | --- | --- |
| [开发者指南](developer-guide.md) | 安装、程序组织、集合选择、快照遍历、回调和字符串处理示例 | 使用 Lynguage 编写程序的开发者 |
| [语言手册](manual.md) | 语言规则、全部容器与函数签名、类型约束、复杂度和错误语义 | 查询语言规则和 API 的开发者 |
| [命令行工具](cli.md) | 安装方式、命令、工作目录和退出状态 | 使用命令行工具的开发者 |
| [EBNF 规范](grammar.ebnf) | 词法、语法、静态语义和运行时语义 | 工具作者和需要精确规则的开发者 |

## 执行方式

Lynguage 提供两种运行方式：

- 字节码虚拟机：`Lynguage run <file.lyn>`
- Go 转译：`Lynguage run --transpile <file.lyn>`

两种方式共用词法分析、语法分析和静态类型检查，并执行相同的语言语义。

`Lynguage emit-go <file.lyn>` 输出转译后的完整 Go 源码。

## 语言范围

当前版本支持：

- 顶层声明和顶层语句
- 静态类型检查和局部类型推断
- 基本数值、布尔值和 UTF-8 字符串
- 条件语句和 `while` 循环
- 函数、递归、结构体和方法
- 泛型函数、泛型结构体和泛型方法
- `Slice<T>` 集合
- Map、Set、有序 Map/Set、Deque、PriorityQueue、BitSet、UnionFind 和 Unicode Trie
- `Option<T>`、只读 `Entry<K,V>`、切片算法、具名函数回调和 Unicode 字符串处理
- `Result<T, E>` 和 `?` 错误传播
- `try/catch` 运行时异常处理
- 控制台输出、时钟、随机数和 UTF-8 文件读写

当前版本采用单文件程序。语法中没有模块导入、`for`、`break`、`continue`、闭包、接口和继承。

## 程序入口

Lynguage 不要求 `main` 函数。结构体、函数和方法可以先使用后声明，顶层语句按源码顺序执行。

```text
def square(value: int) -> int {
    return value * value
}

let input = 6
println(square(input))
```

## 诊断

词法错误、语法错误和静态类型错误在程序执行前报告。未捕获的运行时异常终止程序。诊断包含源文件路径、行号、列号和错误消息。

文件读写错误通过 `Result` 返回。切片越界、整数除零和无效运行时参数通过运行时异常报告。
