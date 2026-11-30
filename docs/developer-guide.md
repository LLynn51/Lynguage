# Lynguage 开发者指南

本指南说明如何使用 Lynguage 编写和运行程序。完整语言规则见[语言手册](manual.md)。

## 快速开始

### 1. 安装命令行工具

Windows 用户在仓库根目录运行：

```powershell
.\scripts\install.ps1
```

安装脚本构建 `Lynguage.exe`，默认安装到 `%LOCALAPPDATA%\Lynguage\bin`，并配置用户级 `LYNGUAGE_HOME` 和 `PATH`。打开新的终端后执行：

```powershell
Lynguage --help
```

Linux 和 macOS 用户可以从源码构建：

```bash
go install ./cmd/lynguage
```

从源码构建需要 Go 1.22 或更高版本。

### 2. 创建程序

创建 `main.lyn`：

```text
def sum_to(limit: int) -> int {
    let current = 1
    let total = 0
    while current <= limit {
        total = total + current
        current = current + 1
    }
    return total
}

println("sum", sum_to(10))
```

### 3. 运行程序

```powershell
Lynguage run .\main.lyn
```

输出：

```console
sum 55
```

使用 Go 转译后端运行同一程序：

```powershell
Lynguage run --transpile .\main.lyn
```

查看生成的 Go 源码：

```powershell
Lynguage emit-go .\main.lyn
```

## 程序结构

Lynguage 程序可以在顶层放置结构体声明、函数声明和可执行语句。程序不要求 `main` 函数。推荐按以下顺序组织单文件程序：

1. 结构体声明
2. 通用函数和方法
3. 业务函数
4. 顶层入口语句

```text
struct Task {
    name: str
    done: bool
}

def (const self: Task) label() -> str {
    if self.done {
        return "完成：" + self.name
    }
    return "待办：" + self.name
}

let task = Task(name: "编写示例", done: false)
println(task.label())
```

当前版本采用单文件程序。多个功能可以通过函数、结构体和方法划分。

## 绑定和类型

`let` 创建可变绑定，`const` 创建只读绑定。两者都要求初始值。

```text
let count = 0
let retries: int32 = 3
const LIMIT = 10
```

局部绑定可以从初始值推断类型。函数参数、函数返回值和结构体字段需要显式类型。

数值类型之间不做隐式转换。使用 `int`、`int32`、`int64`、`float`、`float32` 或 `float64` 执行显式转换：

```text
let small: int32 = 7
let value: int = int(small)
```

## 函数和错误返回

使用 `Result<T, E>` 表示可恢复的失败。`Ok` 表示成功，`Err` 表示失败，`?` 传播失败结果。

```text
def copy_text(source: str, target: str) -> Result<void, str> {
    let content = read_file(source)?
    write_file(target, content)?
    return Ok()
}

println(copy_text("input.txt", "output.txt"))
```

使用 `?` 的函数必须返回 `Result`，并使用相同的错误类型。`Result<void, E>` 使用 `Ok()` 表示成功。

文件读取失败、文件写入失败和无效 UTF-8 内容通过 `Err(str)` 返回。

## 运行时异常

`try/catch` 处理执行期间产生的运行时异常。常见运行时异常包括切片越界、整数除零、空结构体引用和无效的切片参数。

```text
try {
    let values = make_slice<int>(0, 1)
    println(values[0])
} catch (error) {
    println("运行失败", error)
}
```

`catch` 参数是只读 `str`，作用域限于处理分支。`Err` 是普通的 `Result` 值，不触发 `catch`。

## 结构体和方法

结构体构造使用命名实参。每个字段必须初始化一次，字段顺序可以调整。

```text
struct Counter {
    value: int
}

def (self: Counter) add(amount: int) -> void {
    self.value = self.value + amount
}

def (const self: Counter) read() -> int {
    return self.value
}

let counter = Counter(value: 1)
counter.add(2)
println(counter.read())
```

结构体按引用传递。多个绑定可以引用同一个对象。修改对象后，其他引用能够读取修改后的字段值。

只读取直接字段的方法使用 `const self`。修改直接字段的方法使用普通接收者。

## Slice 集合

`Slice<T>` 是当前版本的索引集合类型。

```text
let values = make_slice<int>(2, 4)
values[0] = 10
values[1] = 20
values = append(values, 30)
println(values, len(values), cap(values))
```

`make_slice<T>(length, capacity)` 要求 `0 <= length <= capacity`。有效索引范围为 `0` 到 `len(values) - 1`。

`append` 返回更新后的切片头。追加后应保存返回值：

```text
values = append(values, 40)
```

切片赋值和函数传参会复制切片头。多个切片头可以共享底层存储。扩容后的切片使用新的底层存储。

使用 `while` 遍历切片：

```text
let index = 0
while index < len(values) {
    println(values[index])
    index = index + 1
}
```

## 泛型

泛型函数和泛型结构体使用尖括号声明类型形参：

```text
struct Box<T> {
    value: T
}

def identity<T>(value: T) -> T {
    return value
}

let number = identity(7)
let text = identity<str>("value")
let box = Box(value: number)
println(box.value, text)
```

编译器可以从实参、字段初始值和期望返回类型推断类型实参。显式类型实参必须紧跟被调用名称，例如 `identity<str>("value")`。

## 文件和工作目录

`read_file` 和 `write_file` 处理 UTF-8 文本。相对路径以启动 `Lynguage` 命令时的工作目录为基准。

```text
def save_message(path: str, message: str) -> Result<str, str> {
    write_file(path, message)?
    return read_file(path)
}

println(save_message("message.txt", "你好"))
```

## 选择运行方式

字节码虚拟机适合直接运行程序：

```powershell
Lynguage run .\main.lyn
```

Go 转译模式生成临时 Go 程序并调用 `go build`：

```powershell
Lynguage run --transpile .\main.lyn
```

发布或交付程序前，可以使用两种方式执行同一输入并比较输出。

## 常见诊断

| 情况 | 处理方式 |
| --- | --- |
| 数值类型不一致 | 使用数值类型名显式转换 |
| 条件不是 `bool` | 编写比较表达式或布尔表达式 |
| `append` 后长度没有变化 | 保存 `append` 返回的切片头 |
| `?` 的错误类型不一致 | 统一当前函数和被调用函数的 `Result` 错误类型 |
| 修改 `const` 的直接字段 | 使用 `let` 绑定或只读方法 |
| 非 `void` 函数缺少返回值 | 让所有可完成路径返回声明的类型 |
| 切片越界 | 在访问前检查 `0 <= index < len(values)` |

## 当前语法范围

当前版本不提供模块导入、`for`、`break`、`continue`、闭包、接口、继承和固定长度数组。集合遍历使用 `while`，代码组织使用函数、结构体和方法。
