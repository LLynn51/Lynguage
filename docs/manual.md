# Lynguage 语言手册

本手册记录当前 Lynguage 实现的语言规则。形式化语法和语义见 [EBNF 规范](grammar.ebnf)。程序开发流程见[开发者指南](developer-guide.md)。

## 源文件

Lynguage 源文件使用 UTF-8 编码和 `.lyn` 扩展名。

- 源码区分大小写。
- 一行通常包含一条声明或语句。
- 分号不是合法记号。
- `#` 开始行注释。
- 空行可以出现在顶层和代码块内。
- 圆括号和方括号内的换行不分隔语句。
- 类型形参和类型实参列表允许换行。

标识符以 Unicode 字母或下划线开头，后续可以包含 Unicode 字母、Unicode 十进制数字和下划线。

关键字包括：

`def`、`let`、`const`、`struct`、`if`、`elif`、`else`、`while`、`try`、`catch`、`return`、`true`、`false`、`and`、`or`、`not`。

## 程序结构

程序由结构体声明、函数或方法声明以及语句组成。声明和语句都可以出现在顶层。顶层语句按源码顺序执行。

```text
def add(left: int, right: int) -> int {
    return left + right
}

let result = add(2, 3)
println(result)
```

程序不要求定义 `main` 函数。当前语法采用单文件程序，不包含模块和导入声明。

结构体、函数和方法签名在检查函数体和顶层语句前登记，因此允许函数递归、函数之间相互调用和先调用后声明。

顶层绑定按源码顺序进入作用域。函数体可以引用定义位置之前声明的顶层绑定。函数在绑定完成初始化前读取该绑定时产生运行时异常。

## 字面量

### 整数

整数字面量由 ASCII 数字组成。正号和负号是一元运算符。

```text
let zero = 0
let positive = +12
let negative = -12
```

没有类型上下文时，整数字面量使用 `int`。有 `int32` 或 `int64` 上下文时，字面量采用相应类型，并检查取值范围。

### 浮点数

浮点数字面量包含小数部分、指数部分或两者。示例：`1.5`、`2e3`、`4.5E-2`。

没有类型上下文时，浮点数字面量使用 `float`。有 `float32` 或 `float64` 上下文时，字面量采用相应类型。

### 布尔值

布尔字面量是 `true` 和 `false`。

### 字符串

字符串使用双引号，保存 UTF-8 文本。支持以下转义：

| 转义 | 字符 |
| --- | --- |
| `\n` | 换行 |
| `\r` | 回车 |
| `\t` | 制表符 |
| `\"` | 双引号 |
| `\\` | 反斜杠 |

字符串不能跨物理行书写。

## 类型

| 类型 | 含义 |
| --- | --- |
| `int`、`int64` | 64 位有符号整数，两个名称表示同一类型 |
| `int32` | 32 位有符号整数 |
| `float`、`float64` | 64 位浮点数，两个名称表示同一类型 |
| `float32` | 32 位浮点数 |
| `bool` | 布尔值 |
| `str` | UTF-8 文本 |
| `void` | 无返回值或 `Result` 的空成功值 |
| `Slice<T>` | 元素类型为 `T` 的切片 |
| `Result<T, E>` | 成功类型为 `T`、错误类型为 `E` 的结果 |

`void` 只能用于函数或方法的返回类型，以及 `Result<void, E>` 的成功类型。字段、参数、绑定、切片元素和 `Result` 错误类型不能使用 `void`。

数值类型之间不进行隐式转换。数值类型名可以作为显式转换函数：

```text
let narrow: int32 = 7
let wide: int = int(narrow)
let decimal: float = float(wide)
```

整数运算保留操作数位宽，溢出按对应位宽回绕。浮点运算遵循 Go 的 IEEE 754 行为。

## 绑定和作用域

`let` 创建可变绑定，`const` 创建只读绑定。两种绑定都要求初始值。类型标注可以省略。

```text
let count = 0
let retries: int32 = 3
const LIMIT: int = 10
```

绑定的作用域是当前顶层或代码块。内层作用域可以遮蔽外层名称，同一作用域不能重复声明名称。初始化表达式不能引用正在声明的绑定。

`const` 禁止以下操作：

- 给绑定重新赋值
- 修改该绑定指向的结构体的直接字段
- 通过该绑定调用可变接收者方法

结构体是引用值。其他可变绑定仍可以修改同一对象。嵌套对象和切片元素保留各自的可变性。

## 函数

函数使用 `def` 声明。参数类型和返回类型必须显式标注。

```text
def factorial(value: int) -> int {
    if value <= 1 {
        return 1
    }
    return value * factorial(value - 1)
}

def print_value(value: int) -> void {
    println(value)
}
```

返回 `void` 的函数可以执行到代码块末尾，也可以使用裸 `return`。其他函数的每条可完成控制流路径都必须返回声明的类型。

函数调用使用位置实参。参数数量和类型必须与声明一致。

## 泛型

函数、结构体和方法可以声明类型形参。

```text
struct Box<T> {
    value: T
}

def identity<T>(value: T) -> T {
    return value
}

def (const self: Box<T>) get() -> T {
    return self.value
}

let box = Box(value: identity(7))
let text = identity<str>("value")
println(box.get(), text)
```

编译器可以根据位置实参、结构体字段初始值和期望返回类型推断类型实参。所有类型形参都必须得到唯一且一致的类型。

显式类型实参必须完整提供，并紧跟被调用名称。`identity<str>("value")` 是泛型调用。比较运算符两侧使用空格可以减少歧义。

## 结构体和方法

结构体字段必须标注类型。

```text
struct Point {
    x: int
    y: int
}

let point = Point(y: 2, x: 1)
point.x = 3
println(point.x, point.y)
```

结构体构造使用命名实参。每个字段必须提供一次，字段顺序不限。空结构体使用空实参列表构造。

结构体按引用传递。赋值、传参和返回值复制引用。结构体字段的零值是空引用，访问空引用的字段或调用其方法会产生运行时异常。

方法在 `def` 后声明接收者：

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
```

普通接收者方法可以修改直接字段。`const self` 方法不能修改直接字段，也不能调用同一直接接收者上的可变方法。

结构体没有继承关系。字段名和方法名在同一结构体内不能重复。

## 表达式和运算符

运算符优先级从低到高排列：

| 优先级 | 运算符 | 规则 |
| ---: | --- | --- |
| 1 | `or` | 布尔短路运算 |
| 2 | `and` | 布尔短路运算 |
| 3 | `==`、`!=` | 同类型数值、`bool` 或 `str` |
| 4 | `<`、`<=`、`>`、`>=` | 同类型数值或 `str` |
| 5 | `+`、`-` | 同类型数值；`+` 也连接两个字符串 |
| 6 | `*`、`/`、`%` | 同类型数值；`%` 仅用于整数 |
| 7 | `not`、一元 `+`、一元 `-` | 前缀运算 |
| 8 | 调用、索引、成员访问、`?` | 后缀运算 |

二元运算符左结合，前缀运算符右结合。`and` 和 `or` 从左到右求值并短路。

赋值是语句，不是表达式。赋值目标可以是标识符、结构体字段或切片索引。赋值不能连写。

普通函数和方法只接受位置实参。命名实参只用于结构体构造。调用和类型实参列表允许尾逗号。

## 条件和循环

`if`、`elif` 和 `while` 的条件必须是 `bool`。

```text
let index = 0
while index < 4 {
    if index % 2 == 0 {
        println("even", index)
    } else {
        println("odd", index)
    }
    index = index + 1
}
```

当前语法没有 `for`、`break` 和 `continue`。

## Slice

`Slice<T>` 保存切片头和共享的底层存储。切片头包含数据引用、长度和容量。

```text
let values = make_slice<int>(2, 2)
values[0] = 7
values[1] = 9
values = append(values, 11)
println(values, len(values), cap(values))
```

`make_slice<T>(length, capacity)` 要求 `0 <= length <= capacity`。初始可访问元素使用 `T` 的零值。

索引类型必须是 `int`，有效范围是 `0 <= index < len(slice)`。越界访问产生运行时异常。

赋值和传参复制切片头。多个切片头可以共享底层存储。通过任一共享切片修改元素后，其他切片可以看到修改。

`append` 返回更新后的切片头。长度等于容量时，运行时分配新存储，容量加倍；容量为零时增长到一。原切片头的长度不变。

## Result 和错误传播

`Result<T, E>` 表示成功值或错误值。

```text
def positive(value: int) -> Result<int, str> {
    if value < 0 {
        return Err("negative")
    }
    return Ok(value)
}

def twice(value: int) -> Result<int, str> {
    let checked = positive(value)?
    return Ok(checked * 2)
}

println(twice(7))
println(twice(-1))
```

`Ok(value)` 构造成功结果，`Err(error)` 构造失败结果。缺失的类型实参可以从上下文推断，也可以使用 `Ok<T, E>` 或 `Err<T, E>` 显式指定。

`Result<void, E>` 使用 `Ok()` 表示成功。

后缀 `?` 只能在返回 `Result<U, E>` 的函数或方法中使用。操作数必须是 `Result<T, E>`，并使用相同的错误类型。成功时表达式产生 `T`；失败时当前函数立即返回原错误。

## 运行时异常

`try/catch` 捕获运行时异常：

```text
try {
    println(1 / 0)
} catch (error) {
    println("计算失败", error)
}
```

`catch (error)` 中的名称是只读 `str`，只在处理分支内可见。字符串包含不带源码位置的错误消息。

异常可以跨函数和方法调用传播。嵌套处理器从最内层开始匹配。`catch` 分支中产生的新异常继续向外传播。

以下操作可以产生运行时异常：

- 整数除零或取余零
- 切片参数无效、容量过大或索引越界
- `rand_int` 的上界不是正数
- 访问空结构体引用
- 在初始化前间接读取顶层绑定
- 控制台输出失败

`Err` 是 `Result` 值，不属于运行时异常。

## 内置函数

| 签名 | 行为 |
| --- | --- |
| `println(values...) -> void` | 用一个空格分隔实参并输出一行；允许零个实参 |
| `clock_ns() -> int` | 返回 Unix 纪元以来的纳秒数 |
| `rand_int(upper: int) -> int` | 返回半开区间 `[0, upper)` 内的随机整数 |
| `make_slice<T>(length: int, capacity: int) -> Slice<T>` | 创建切片 |
| `len<T>(slice: Slice<T>) -> int` | 返回切片长度 |
| `cap<T>(slice: Slice<T>) -> int` | 返回切片容量 |
| `append<T>(slice: Slice<T>, item: T) -> Slice<T>` | 追加元素并返回更新后的切片头 |
| `read_file(path: str) -> Result<str, str>` | 读取 UTF-8 文本 |
| `write_file(path: str, data: str) -> Result<void, str>` | 创建或覆盖 UTF-8 文本文件 |

`println` 不能输出 `void`。切片显示为 `[item item]`，结构体显示为 `Type{field: value}`，结果显示为 `Ok(value)`、`Ok()` 或 `Err(error)`。循环结构体引用显示为 `Type{...}`，空结构体引用显示为 `nil`。

文件路径相对于进程工作目录解析。`read_file` 在文件错误或内容不是有效 UTF-8 时返回 `Err(str)`。`write_file` 在系统写入失败时返回 `Err(str)`。

## 零值

| 类型 | 零值 |
| --- | --- |
| 整数和浮点数 | `0` |
| `bool` | `false` |
| `str` | 空字符串 |
| `Slice<T>` | 长度和容量均为零的空切片 |
| 结构体 | 空引用 |
| `Result<T, E>` | `Err(E 的零值)` |

零值用于 `make_slice` 初始化新元素。

## 诊断和执行

词法错误、语法错误和静态类型错误在执行前报告。诊断格式包含源文件路径、行号、列号和消息。

未被 `try/catch` 捕获的运行时异常终止程序，并报告异常发生位置。命令行和执行方式见[命令行工具文档](cli.md)。
