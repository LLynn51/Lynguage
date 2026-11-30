# Lynguage

Lynguage 是一门静态类型编程语言。当前实现提供字节码虚拟机和 Go 转译后端，支持函数、结构体、泛型、切片、结果类型、运行时异常处理和 UTF-8 文件读写。

源文件使用 `.lyn` 扩展名。程序由顶层声明和顶层语句组成，不要求定义 `main` 函数。

## 环境要求

- 从源码构建或安装命令行工具时需要 Go 1.22 或更高版本。
- 使用字节码虚拟机运行已安装的命令行工具时不需要 Go。
- 使用 `run --transpile` 时需要系统能够执行 `go build`。

Linux/macOS 使用 `go install ./cmd/lynguage` 安装后，命令名为 `lynguage`；Windows 示例使用 `Lynguage`。

## 快速开始

Windows 用户可以在仓库根目录安装命令行工具：

```powershell
.\scripts\install.ps1
```

打开新的终端，创建 `main.lyn`：

```text
def greet(name: str) -> str {
    return "你好，" + name
}

println(greet("Lynguage"))
```

运行程序：

```powershell
Lynguage run .\main.lyn
```

输出：

```console
你好，Lynguage
```

也可以直接从源码运行：

```powershell
go run ./cmd/lynguage run .\main.lyn
```

## 命令

| 命令 | 作用 |
| --- | --- |
| `Lynguage run <file.lyn>` | 使用字节码虚拟机运行程序 |
| `Lynguage run --transpile <file.lyn>` | 转译为 Go，构建后运行 |
| `Lynguage emit-go <file.lyn>` | 把生成的 Go 源码写入标准输出 |

文件路径和程序中的相对文件路径都以运行命令时的工作目录为基准。

## 当前能力

- 基本类型：`int`、`int32`、`int64`、`float`、`float32`、`float64`、`bool`、`str` 和 `void`
- `let`、`const` 和局部类型推断
- `if`、`elif`、`else` 和 `while`
- 函数、递归、结构体和方法
- 泛型函数、泛型结构体和泛型方法
- `Slice<T>`、索引、长度、容量和追加
- `Option<T>`、`Entry<K,V>`、Map、Set、有序 Map/Set、Deque、PriorityQueue、BitSet、UnionFind 和 Unicode Trie
- 切片截取、复制、增删、查找、稳定排序，以及 `map`、`filter`、`reduce`、`sort_by` 具名函数回调
- Unicode 字符串处理、数值解析，以及 Option/Result 查询与提取
- `Result<T, E>`、`Ok`、`Err` 和 `?`
- `try/catch` 运行时异常处理
- 控制台输出、随机数、时钟和 UTF-8 文件读写
- 字节码虚拟机和 Go 转译后端

当前语法采用单文件程序，不提供模块导入、`for`、`break`、`continue`、闭包、接口和继承。

## 文档

- [官方文档](docs/README.md)：文档入口和能力范围
- [开发者指南](docs/developer-guide.md)：使用 Lynguage 编写程序
- [语言手册](docs/manual.md)：语言语法和语义
- [命令行工具](docs/cli.md)：安装和命令说明
- [EBNF 规范](docs/grammar.ebnf)：词法、语法和语义规则
- [Agent Skill](app/SKILL.md)：指导 Agent 生成和修改 Lynguage 程序

集合构造器、完整函数签名、类型约束、复杂度和错误行为统一记录在[语言手册](docs/manual.md)；集合选择、快照遍历、具名函数回调和字符串处理示例见[开发者指南](docs/developer-guide.md)。

## 示例

- [map.lyn](tests/pass/map.lyn)、[deque.lyn](tests/pass/deque.lyn)、[priority_queue.lyn](tests/pass/priority_queue.lyn)：按数据结构组织的黑盒用例
- [slice_callbacks.lyn](tests/pass/slice_callbacks.lyn)：具名函数和泛型函数回调
- [bubble_sort.lyn](tests/testdata/bubble_sort.lyn)：切片、循环和原地排序
- [phase3.lyn](tests/testdata/phase3.lyn)：结构体、方法、切片和结果传播
- `tests/pass/`：各项语言能力的最小示例
- `tests/fail/`：静态错误和运行时错误示例

## 验证

运行全部测试：

```powershell
go test ./...
```

端到端测试会使用字节码虚拟机和 Go 转译后端执行同一组程序，并比较输出。
