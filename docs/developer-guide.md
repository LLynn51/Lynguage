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

从源码构建需要 Go 1.22 或更高版本。Linux/macOS 安装后的命令名为 `lynguage`；后续 Windows 示例使用 `Lynguage`，在区分大小写的系统上改用 `lynguage`。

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

`try/catch` 处理执行期间产生的运行时异常。常见运行时异常包括切片/容器索引越界、整数除零、空结构体或容器引用、无值 `unwrap`、无效区间和 BitSet 位数不匹配。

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

`Slice<T>` 提供按整数索引访问的动态序列；字典、集合、队列等类型见下文的选择表。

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

## 选择集合

| 需求 | 类型与构造器 | 常用操作 |
| --- | --- | --- |
| 按键查找、计数 | `Map<K,V>`；`make_map<K,V>()` | `set`、`get`、`contains`、`remove` |
| 去重和成员判断 | `Set<T>`；`make_set<T>()` | `add`、`contains`、`union`、`intersection`、`difference` |
| 排序遍历、区间查询 | `OrderedMap<K,V>`、`OrderedSet<T>`；`make_ordered_map`、`make_ordered_set` | `first`、`last`、`lower_bound`、`upper_bound`、`range` |
| 栈、FIFO、BFS | `Deque<T>`；`make_deque<T>()` | `push_front`、`push_back`、`pop_front`、`pop_back` |
| 最优任务、最短路 | `PriorityQueue<T>`；`make_min_priority_queue<T>()`、`make_max_priority_queue<T>()` | `push(value, priority)`、`peek`、`pop` |
| 大量布尔标记 | `BitSet`；`make_bitset(size)` | `set`、`reset`、`test`、`count` |
| 连通分量 | `UnionFind`；`make_union_find(size)` | `find`、`union`、`connected`、`component_size` |
| Unicode 前缀检索 | `Trie<V>`；`make_trie<V>()` | `set`、`get`、`starts_with`、`keys_with_prefix` |

Map/Set 按插入顺序返回快照，键或元素限于整数、布尔值、字符串。有序容器按键排序，键或元素限于数值和字符串。Map/Set 平均增删查 O(1)，有序容器 O(log n)，Deque 两端插入均摊 O(1)，优先队列入队/出队 O(log n)。完整签名、浮点排序规则和复杂度见[语言手册](manual.md)。

除切片外，上表容器都按引用共享。使用构造器初始化；从切片元素取得的容器零值是空引用。`len`、`is_empty` 支持这些容器和字符串；BitSet 的长度是固定位数，空表示所有位均未设置；UnionFind 的长度是元素总数。`cap` 仅支持切片。

### 查找结果与快照

查无结果和空队列返回 `Option<T>`，用 `is_some`/`is_none` 判断，或用 `unwrap_or` 提供默认值。只有确定有值时才使用 `unwrap`。`Result` 也支持 `is_ok`、`is_err`、`unwrap`、`unwrap_err`、`unwrap_or`；可恢复错误继续使用 `?` 传播。

```text
let scores = make_map<str,int>()
scores.set("Alice", 90)
scores.set("Bob", 80)
println(scores.get("Alice").unwrap_or(0))
let entries = scores.entries()
let index = 0
while index < len(entries) {
    println(entries[index].key, entries[index].value)
    index = index + 1
}
```

`keys`、`values`、`entries`、`to_slice` 和范围查询返回独立的浅快照。`Entry<K,V>` 的 `key`、`value` 字段只读，但其中的对象仍共享引用。Map/Set 覆盖不改变位置，删除后重插放到末尾；集合运算创建新容器。

### 双端队列与优先队列

```text
let queue = make_deque<str>()
queue.push_back("first")
queue.push_back("second")
while not is_empty(queue) {
    println(queue.pop_front().unwrap())
}
let tasks = make_min_priority_queue<str>()
tasks.push("later", 3)
tasks.push("urgent", 1)
println(tasks.pop().unwrap())
```

优先队列中相同优先级的项按入队顺序取出；优先级允许负数。BitSet 和 UnionFind 的索引必须处于 `[0,size)`，BitSet 集合运算要求两侧位数相等。

## 切片算法与回调

`slice` 创建共享存储的半开区间视图；`clone` 创建独立浅复制。`extend`、`insert`、`remove_at`、`pop` 与 `append` 一样，必须保存返回的切片头。`reverse`、`sort` 原地修改元素。`contains`、`index_of` 支持标量相等查询，`binary_search` 要求输入已升序排序；查无结果和空切片最值返回 `None`。

`map`、`filter`、`reduce`、`sort_by` 接受具名用户函数，也可自动推断泛型函数的类型实参。它们不接受方法、内置函数、函数变量或闭包。

```text
def twice(value: int) -> int { return value * 2 }
def positive(value: int) -> bool { return value > 0 }
def sum(acc: int, value: int) -> int { return acc + value }
def descending(a: int, b: int) -> bool { return a > b }
let values = make_slice<int>(0,0)
values = append(values, 3)
values = append(values, -1)
values = append(values, 2)
println(map(values, twice), filter(values, positive), reduce(values, 0, sum))
sort_by(values, descending)
println(values)
```

默认排序、二分、最值支持数值和字符串，自定义 `sort_by` 可排序结构体。比较器应构成严格弱序；排序稳定。回调读取输入浅快照；回调异常可由 `try/catch` 捕获。`sort_by` 比较成功后才写回，回调本身的副作用仍保留。

## 字符串与数值解析

`len`、`char_len`、`substring` 按 Unicode 码点计算，`byte_len` 按 UTF-8 字节计算；码点数量不等于用户感知字符的字素簇数量。`substring` 使用半开区间，不支持直接对字符串写 `text[index]`。

```text
let parts = split("你好,世界", ",")
println(join(parts, " / "), byte_len("你好"), char_len("你好"))
println(substring("你好", 0, 1), trim("  hello  "))
println(replace("aaa", "a", "b"), starts_with("你好", "你"), ends_with("你好", "好"))
println(parse_int("42").unwrap_or(0), parse_float("2.5").unwrap_or(0.0))
```

`split` 保留空段；空分隔符按码点拆分。`replace` 替换全部匹配。`parse_int` 按十进制解析 64 位有符号整数；解析失败或溢出返回 `Err(str)`，不会触发 `catch`。解析不自动去除首尾空白，需要时先 `trim`。`to_str` 使用与 `println` 相同的格式，不附加换行。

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
| 切片增删后长度没有变化 | 保存 `append`、`extend`、`insert`、`remove_at`、`pop` 返回的切片头 |
| Map/Set 键类型不合法 | 使用整数、布尔值或字符串；有序容器使用数值或字符串 |
| `unwrap` 失败 | 先查询状态，或用 `unwrap_or` 提供默认值 |
| 操作容器空引用 | 用对应的 `make_*` 构造器初始化 |
| 回调参数不合法 | 直接传入参数和返回类型匹配的具名用户函数 |
| `?` 的错误类型不一致 | 统一当前函数和被调用函数的 `Result` 错误类型 |
| 修改 `const` 的直接字段 | 使用 `let` 绑定或只读方法 |
| 非 `void` 函数缺少返回值 | 让所有可完成路径返回声明的类型 |
| 切片越界 | 在访问前检查 `0 <= index < len(values)` |

## 当前语法范围

当前版本不提供模块导入、`for`、`break`、`continue`、闭包、接口、继承和固定长度数组。集合遍历使用 `while`，代码组织使用函数、结构体和方法。
