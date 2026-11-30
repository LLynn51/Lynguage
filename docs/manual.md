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
| `Option<T>` | 有值 `Some(value)` 或无值 `None<T>()` |
| `Entry<K,V>` | 只读键值对字段 `key`、`value` |
| `Map<K,V>`、`Set<T>` | 保留插入顺序的哈希字典和集合 |
| `OrderedMap<K,V>`、`OrderedSet<T>` | 基于 AVL 树的有序字典和集合 |
| `Deque<T>` | 环形缓冲区双端队列 |
| `PriorityQueue<T>` | 稳定的最小或最大二叉堆 |
| `BitSet`、`UnionFind` | 位集合、并查集 |
| `Trie<V>` | Unicode 码点前缀树，键为 `str` |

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

## 具名函数回调

以下函数接受具名用户函数作为回调，也支持自动推断泛型回调。回调不能是方法、内置函数、函数变量或闭包。`Callback` 是下表的签名记法，不是可声明的语言类型。

| 函数 | 回调类型与行为 |
| --- | --- |
| `map<T,U>(values: Slice<T>, transform: Callback<T,U>) -> Slice<U>` | 对每项调用 `transform(value) -> U`，返回新切片 |
| `filter<T>(values: Slice<T>, predicate: Callback<T,bool>) -> Slice<T>` | 保留谓词为真的项，保持顺序 |
| `reduce<T,A>(values: Slice<T>, initial: A, combine: Callback<A,T,A>) -> A` | 从左到右调用 `combine(acc,value) -> A`；空切片返回 initial |
| `sort_by<T>(values: Slice<T>, less: Callback<T,T,bool>) -> void` | 按 `less(a,b) -> bool` 原地稳定排序；比较器必须构成严格弱序 |

回调从输入的浅快照读取，避免回调修改原切片影响待处理的元素序列。回调异常可在回调内或调用外捕获，诊断保留异常发生位置。`sort_by` 仅在比较全部成功后写回排序结果；回调自身的副作用仍然保留。

```text
def twice(value: int) -> int { return value * 2 }
def sum(acc: int, value: int) -> int { return acc + value }
let values = append(make_slice<int>(0,0), 3)
println(map(values, twice), reduce(values, 0, sum))
```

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

结构体按引用传递。赋值、传参和返回值复制引用。结构体类型的零值是空引用，访问空引用的字段或调用其方法会产生运行时异常。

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

## 集合通用语义

- 引用容器是引用值：赋值、传参和返回共享同一个容器。`const` 绑定禁止直接调用可变方法，仍沿用语言现有的浅只读规则。
- `Option<T>`、`Entry<K,V>` 是值；`Entry` 的 `key`、`value` 字段只读。载荷中的结构体和集合仍共享引用。
- `len(value) -> int` 支持切片、字符串、Map、Set、有序 Map/Set、Deque、PriorityQueue、BitSet、UnionFind、Trie；不支持 Option 和 Entry。字符串长度按 Unicode 码点计；BitSet 长度是位数，UnionFind 长度是元素总数。
- `is_empty(value) -> bool` 支持上述类型。BitSet 在没有任何置位时为空，其他类型在长度为零时为空。
- `cap<T>(values: Slice<T>) -> int` 仍只适用于切片。
- 查无结果、空队列和空堆返回 `None`。无效范围、越界、空值 `unwrap`、空切片 `pop` 和 BitSet 大小不匹配产生可被 `try/catch` 捕获的运行时异常。
- `keys`、`values`、`entries`、`to_slice` 和范围查询返回独立切片快照；其中的对象按引用共享，不做深复制。
- 内置类型、构造器和全局函数名是保留的顶层名称。旧程序如定义了 `Entry`、`min` 等同名名称，需要重命名。

## 字符串处理与转换

| 全局函数 | 行为 |
| --- | --- |
| `byte_len(value: str) -> int` | UTF-8 字节数 |
| `char_len(value: str) -> int` | Unicode 码点数，与 `len(str)` 一致；不按字素簇计数 |
| `substring(value: str, start: int, end: int) -> str` | 按码点截取 `[start,end)` |
| `split(value: str, separator: str) -> Slice<str>` | 按分隔符拆分，保留空段；空分隔符按码点拆分 |
| `join(values: Slice<str>, separator: str) -> str` | 连接字符串 |
| `trim(value: str) -> str` | 去除首尾 Unicode 空白 |
| `replace(value: str, old: str, new: str) -> str` | 替换全部匹配；空 old 在码点边界插入 |
| `starts_with(value: str, prefix: str) -> bool` | 前缀判断 |
| `ends_with(value: str, suffix: str) -> bool` | 后缀判断 |
| `to_str<T>(value: T) -> str` | 使用与 `println` 一致的格式，不附加换行，支持循环引用截断 |
| `parse_int(value: str) -> Result<int,str>` | 十进制有符号 64 位解析；允许符号，不自动去空白，错误与溢出返回 Err |
| `parse_float(value: str) -> Result<float,str>` | 64 位浮点解析；支持指数、NaN、Inf；错误与超出范围返回 Err |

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

### 切片操作与查找

| 全局函数 | 行为 |
| --- | --- |
| `slice<T>(values: Slice<T>, start: int, end: int) -> Slice<T>` | `[start,end)` 视图，共享存储，容量为原容量减 start |
| `clone<T>(values: Slice<T>) -> Slice<T>` | 浅复制为独立切片；长度与容量相等 |
| `extend<T>(values: Slice<T>, other: Slice<T>) -> Slice<T>` | 批量追加，支持自身追加 |
| `insert<T>(values: Slice<T>, index: int, value: T) -> Slice<T>` | 在 `[0,len]` 位置插入 |
| `remove_at<T>(values: Slice<T>, index: int) -> Slice<T>` | 删除并向前移动后续元素 |
| `pop<T>(values: Slice<T>) -> Slice<T>` | 删除末尾，返回缩短的切片头；空切片异常 |
| `reverse<T>(values: Slice<T>) -> void` | 原地反转 |
| `sort<T>(values: Slice<T>) -> void` | 原地稳定升序排序 |
| `contains<T>(values: Slice<T>, value: T) -> bool` | 是否存在 |
| `index_of<T>(values: Slice<T>, value: T) -> Option<int>` | 首个匹配下标 |
| `binary_search<T>(values: Slice<T>, value: T) -> Option<int>` | 升序切片中的首个匹配下标；调用者保证已排序 |
| `min<T>(values: Slice<T>) -> Option<T>` | 最小值；空切片无值 |
| `max<T>(values: Slice<T>) -> Option<T>` | 最大值；空切片无值 |

`extend`、`insert`、`remove_at`、`pop` 与 `append` 一样，必须保存返回的切片头。已有别名可能观察到元素移动，但其长度保持不变；移除末尾后的原存储槽位不会自动清零。

`contains`、`index_of` 的元素限于数值、布尔和字符串，使用语言标量相等语义。`sort`、`binary_search`、`min`、`max` 的元素限于数值和字符串，排序规则与有序容器一致。

## Option

`Option<T>` 表示有值或无值，适用于查无结果、空队列等正常情况。零值为 `None`。

| API | 返回值与行为 |
| --- | --- |
| `Some<T>(value: T) -> Option<T>` | 有值 |
| `None<T>() -> Option<T>` | 无值；可从期望类型推断 `T` |
| `option.is_some() -> bool` | 是否有值 |
| `option.is_none() -> bool` | 是否无值 |
| `option.unwrap() -> T` | 提取值；无值时异常 |
| `option.unwrap_or(default: T) -> T` | 无值时返回默认值 |

查询和提取方法也提供同名全局函数，接收者作为第一个实参；例如 `is_some(option)`、`unwrap_or(result, 0)`。默认值实参始终按普通调用规则求值。

## Entry

`Entry<K,V>` 是键值对值类型，由 Map、OrderedMap、Trie 的快照或有序查询返回。`key`、`value` 两个字段只读；复制 Entry 会复制字段值，其中的对象引用和切片存储仍然共享。两个字段分别使用各自类型的零值。

## Map 与 Set

构造器：

```signature
make_map<K,V>() -> Map<K,V>
make_set<T>() -> Set<T>
```

Map 的 `K`、Set 的 `T` 只允许 `int`、`int32`、`int64`、`bool`、`str`。这些约束会沿泛型调用传播，并在实例化时检查。

| Map 方法 | 说明 |
| --- | --- |
| `set(key: K, value: V) -> void` | 插入或覆盖 |
| `get(key: K) -> Option<V>` | 查找 |
| `contains(key: K) -> bool` | 判断键是否存在 |
| `remove(key: K) -> Option<V>` | 删除并返回原值 |
| `keys() -> Slice<K>` | 键快照 |
| `values() -> Slice<V>` | 值快照 |
| `entries() -> Slice<Entry<K,V>>` | 键值对快照 |
| `clear() -> void` | 清空 |

| Set 方法 | 说明 |
| --- | --- |
| `add(value: T) -> bool` | 新增时为 `true` |
| `contains(value: T) -> bool` | 成员查询 |
| `remove(value: T) -> bool` | 实际删除时为 `true` |
| `union(other: Set<T>) -> Set<T>` | 并集 |
| `intersection(other: Set<T>) -> Set<T>` | 交集 |
| `difference(other: Set<T>) -> Set<T>` | 左侧独有元素 |
| `to_slice() -> Slice<T>` | 元素快照 |
| `clear() -> void` | 清空 |

底层使用哈希表，增删查平均 O(1)。快照保留插入顺序；覆盖不改变位置，删除后重新插入放到末尾。集合运算创建新容器：保留左侧顺序，并集再追加右侧独有元素，不修改输入。

```text
let scores = make_map<str,int>()
scores.set("Alice", 90)
scores.set("Bob", 80)
println(scores.get("Alice").unwrap_or(0), scores.keys())
```

## OrderedMap 与 OrderedSet

```signature
make_ordered_map<K,V>() -> OrderedMap<K,V>
make_ordered_set<T>() -> OrderedSet<T>
```

使用 AVL 平衡树，增删查 O(log n)。键或元素允许数值类型和 `str`，不允许 `bool`。提供 Map/Set 的全部对应方法，其容器参数和返回值使用 `OrderedMap`/`OrderedSet`；快照和集合运算结果按升序排列。

附加方法中，OrderedMap 的 `R` 为 `Entry<K,V>`，OrderedSet 的 `R` 为 `T`，`Key` 为键或元素类型：

| 方法 | 行为 |
| --- | --- |
| `first() -> Option<R>` | 最小键对应项 |
| `last() -> Option<R>` | 最大键对应项 |
| `lower_bound(key: Key) -> Option<R>` | 第一个大于等于 key 的项 |
| `upper_bound(key: Key) -> Option<R>` | 第一个大于 key 的项 |
| `range(start: Key, end: Key) -> Slice<R>` | 半开区间 `[start,end)`；O(log n + k)，反向区间为空 |

浮点排序将 NaN 放在所有其他值前，所有 NaN 视为同一个有序键；正负零视为相同键。字符串按 UTF-8 字典序排序。

## Deque

`make_deque<T>() -> Deque<T>` 创建双端队列，使用可增长的环形缓冲区，两端插入均摊 O(1)，两端弹出 O(1)。可用于栈、FIFO 队列和 BFS。

| 方法 | 返回类型 |
| --- | --- |
| `push_front(value: T)`、`push_back(value: T)` | `void` |
| `pop_front()`、`pop_back()` | `Option<T>`，删除并返回 |
| `front()`、`back()` | `Option<T>`，仅查看 |
| `to_slice()` | `Slice<T>`，从前到后 |
| `clear()` | `void` |

## PriorityQueue

```signature
make_min_priority_queue<T>() -> PriorityQueue<T>
make_max_priority_queue<T>() -> PriorityQueue<T>
```

| 方法 | 说明 |
| --- | --- |
| `push(value: T, priority: int) -> void` | 插入任意载荷；优先级允许负数 |
| `peek() -> Option<T>` | 查看最优项 |
| `pop() -> Option<T>` | 删除并返回最优项 |
| `clear() -> void` | 清空，保留最大/最小方向 |

使用二叉堆；`push`、`pop` 为 O(log n)，`peek` 为 O(1)。最小队列先取较小优先级，最大队列先取较大优先级；相同优先级按入队顺序取出。

## BitSet

`make_bitset(size: int) -> BitSet` 创建固定数量、全部清零的位。合法索引为 `[0,size)`。使用 64 位字压缩存储。

| 方法 | 返回类型 |
| --- | --- |
| `set(index: int)`、`reset(index: int)` | `void` |
| `test(index: int)`、`contains(index: int)` | `bool` |
| `count()` | `int`，置位数量 |
| `to_slice()` | `Slice<int>`，置位索引，升序 |
| `union(other: BitSet)`、`intersection(other: BitSet)`、`difference(other: BitSet)` | 新 `BitSet`；位数必须一致 |
| `clear()` | `void`，清零所有位，保留位数 |

## UnionFind

`make_union_find(size: int) -> UnionFind` 创建编号为 `[0,size)` 的独立元素。使用路径压缩和按集合大小合并。

| 方法 | 说明 |
| --- | --- |
| `find(index: int) -> int` | 集合代表；代表值可能因后续合并改变 |
| `union(a: int, b: int) -> bool` | 合并两个集合，实际合并时为 `true` |
| `connected(a: int, b: int) -> bool` | 是否连通 |
| `component_size(index: int) -> int` | 所属集合元素数量 |

## Trie

`make_trie<V>() -> Trie<V>` 创建 Unicode 码点前缀树；键固定为 `str`，允许空字符串。增删查按键长 O(m)，删除时回收空路径。

提供 Map 的对应方法，`K` 固定为 `str`；`keys()`、`values()`、`entries()` 按键的字典序返回。另有：

```signature
starts_with(prefix: str) -> bool
keys_with_prefix(prefix: str) -> Slice<str>
```

`starts_with` 在至少存在一个匹配键时返回 `true`，空树对空前缀返回 `false`。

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

### Result 查询与提取

| API | 返回值与行为 |
| --- | --- |
| `result.is_ok() -> bool` | 是否成功 |
| `result.is_err() -> bool` | 是否失败 |
| `result.unwrap() -> T` | 提取成功值；失败时异常；支持 `Result<void,E>` |
| `result.unwrap_err() -> E` | 提取错误值；成功时异常 |
| `result.unwrap_or(default: T) -> T` | 失败时返回默认值；用于非 `void` 成功类型 |

查询和提取方法也提供同名全局函数，接收者作为第一个实参；例如 `is_some(option)`、`unwrap_or(result, 0)`。默认值实参始终按普通调用规则求值。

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
- 访问空结构体引用或操作空容器引用
- 无值 Option、Err 的 unwrap，或 Ok 的 unwrap_err
- 无效子串/切片范围、空切片 pop、BitSet 位数不匹配或容器索引越界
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
| `len(value) -> int` | 支持字符串和引用容器，返回码点数或集合长度；BitSet 返回位数 |
| `is_empty(value) -> bool` | 支持与 len 相同的类型；BitSet 判断是否全部清零 |
| `cap<T>(slice: Slice<T>) -> int` | 返回切片容量 |
| `append<T>(slice: Slice<T>, item: T) -> Slice<T>` | 追加元素并返回更新后的切片头 |
| `read_file(path: str) -> Result<str, str>` | 读取 UTF-8 文本 |
| `write_file(path: str, data: str) -> Result<void, str>` | 创建或覆盖 UTF-8 文本文件 |

`println` 不能输出 `void`。切片显示为 `[item item]`，结构体显示为 `Type{field: value}`，结果显示为 `Ok(value)`、`Ok()` 或 `Err(error)`。Option 显示为 `Some(value)` 或 `None`，Entry 显示为 `Entry{key: k, value: v}`，引用容器显示为 `Type{items}`。循环对象引用显示为 `Type{...}`，空引用显示为 `nil`。

文件路径相对于进程工作目录解析。`read_file` 在文件错误或内容不是有效 UTF-8 时返回 `Err(str)`。`write_file` 在系统写入失败时返回 `Err(str)`。

完整的容器方法、切片算法、字符串与转换函数分别列在本手册对应章节；构造器签名是调用说明，不是可执行源码。

## 零值

| 类型 | 零值 |
| --- | --- |
| 整数和浮点数 | `0` |
| `bool` | `false` |
| `str` | 空字符串 |
| `Slice<T>` | 长度和容量均为零的空切片 |
| 结构体 | 空引用 |
| `Result<T, E>` | `Err(E 的零值)` |
| `Option<T>` | `None` |
| `Entry<K,V>` | 两个字段各自的零值 |
| Map、Set、有序 Map/Set、Deque、PriorityQueue、BitSet、UnionFind、Trie | 空引用；调用方法或查询长度前须用构造器初始化 |

零值用于 `make_slice` 初始化新元素。

## 诊断和执行

词法错误、语法错误和静态类型错误在执行前报告。诊断格式包含源文件路径、行号、列号和消息。

未被 `try/catch` 捕获的运行时异常终止程序，并报告异常发生位置。命令行和执行方式见[命令行工具文档](cli.md)。
